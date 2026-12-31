package main

// This file holds the package-level interface machinery: the
// implementation↔.gomi conformance pass shared by `gom check` and
// `gom build`, and `gom info`'s draft generation (docs/spec.md
// section 7; docs/sketch/2026-11-05-moon-cli-command-structure.md).
// Like the rest of cmd/gom it stays a thin layer — the comparison
// itself lives in internal/iface, compilation in internal/build.

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/goimport"
	"github.com/podhmo/gom/internal/gomimport"
	"github.com/podhmo/gom/internal/iface"
	gomstd "github.com/podhmo/gom/internal/stdlib"
	"github.com/podhmo/gom/internal/syntax"
)

// --- the conformance pass ---

// pkgGroup is one package's implementation files within one
// directory, as far as this run knows them: a package is a directory
// concept even though the driver compiles file-by-file.
type pkgGroup struct {
	dir     string
	name    string
	results []*build.Result
	inputs  []input
	errored bool // a member produced an error diagnostic
}

// checkInterfaces runs the spec section 7.4–7.6 pass after every
// input compiled: each library package gets exactly one
// "<package>.gomi"; the implementation must match it (E0603), a
// missing one is E0601, a .gomi whose name fits no package in its
// directory is stray (E0604). Diagnostics append to rep; sources of
// discovered files join srcs so their spans resolve.
//
// The pass is directory-scoped: it discovers sibling .gomi files
// even when the user passed one file, because the contract binds
// the package, not the argument list. Package clauses of
// not-compiled siblings are parsed for the completeness census —
// their own diagnostics stay out (they are not inputs).
//
// It returns the results of failed package groups so `gom build`
// and `gom test` can withhold their outputs: generated code for a
// package whose interface contract failed is not an artifact to
// keep — writing it would produce a stale, unverifiable package
// (`gom test` also keeps the package out of the `go test` run).
func checkInterfaces(inputs []input, results []*build.Result, rep *diag.Report, srcs map[string][]byte, bc *buildCache, gomi *gomiSourceCache) map[*build.Result]bool {
	failed := map[*build.Result]bool{}
	groups := map[string]*pkgGroup{}
	gomiInputs := map[string]int{} // path → input index
	for i, in := range inputs {
		// filepath.Dir already Cleans, so equivalent spellings like
		// `pkg/../pkg/a.gom` and `pkg/b.gom` group correctly either
		// way — the .gom grouping itself needs no normalization.
		dir := filepath.Dir(in.path)
		if in.iface {
			// The map key must be the cleaned path: the `want`
			// lookup below is built by filepath.Join, which is
			// always clean. An input spelled
			// `pkg/../pkg/ex.gomi` would otherwise miss
			// gomiInputs[want], fall through to
			// os.ReadFile+compileInput, and report the same
			// .gomi's diagnostics a second time.
			gomiInputs[filepath.Clean(in.path)] = i
			continue
		}
		r := results[i]
		if r == nil || r.Typed == nil {
			continue
		}
		key := dir + "\x00" + r.Typed.Package
		g := groups[key]
		if g == nil {
			g = &pkgGroup{dir: dir, name: r.Typed.Package}
			groups[key] = g
		}
		g.results = append(g.results, r)
		g.inputs = append(g.inputs, in)
		if r.Diagnostics.HasError() {
			g.errored = true
		}
	}

	// Deterministic order: by directory, then package name.
	keys := slices.Sorted(maps.Keys(groups))
	dirs := map[string]bool{}
	for _, k := range keys {
		dirs[groups[k].dir] = true
	}

	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		// The .gomi files the directory holds — inputs plus any
		// siblings discovered on disk.
		gomiSet := map[string]bool{}
		for _, m := range filepathGomis(dir) {
			gomiSet[m] = true
		}
		for p := range gomiInputs {
			// Keys are stored cleaned so the Join'd `want`
			// lookup hits; filepath.Dir Cleans anyway, so this
			// dir comparison holds for any spelling.
			if filepath.Dir(p) == dir {
				gomiSet[p] = true
			}
		}
		gomis := slices.Sorted(maps.Keys(gomiSet))
		consumed := map[string]bool{}

		var census map[string]int // lazily: package name → .gom count
		for _, key := range keys {
			g := groups[key]
			if g.dir != dir || g.name == "main" {
				// package main is the program root — it has no
				// interface contract (spec section 7.4).
				continue
			}
			hasProductionInput := false
			for _, in := range g.inputs {
				if !syntax.IsTestOnlyFile(in.path) {
					hasProductionInput = true
					break
				}
			}
			if !hasProductionInput {
				// A package consisting only of `_test.gom` files has no
				// production surface for a .gomi to contract.
				continue
			}
			want := filepath.Join(dir, g.name+".gomi")
			var gomiRes *build.Result
			if idx, ok := gomiInputs[want]; ok {
				gomiRes = results[idx]
			} else if b, err := os.ReadFile(want); err == nil {
				gomiRes = compileInput(input{path: want, src: b, iface: true}, bc, gomi)
				if gomiRes != nil {
					rep.Diagnostics = append(rep.Diagnostics, gomiRes.Diagnostics...)
					srcs[want] = b
				}
			}
			if gomiRes == nil {
				// A group whose implementation already failed is not a
				// verifiable interface target; its own diagnostics explain.
				if !g.errored {
					rep.Diagnostics = append(rep.Diagnostics, missingInterface(g))
				}
				failGroup(failed, g)
				continue
			}
			consumed[want] = true
			if gomiRes.Diagnostics.HasError() || gomiRes.Typed == nil || g.errored {
				// The contract could not be verified — the broken
				// .gomi or errored member's own diagnostics explain;
				// withhold the group's outputs all the same.
				failGroup(failed, g)
				continue // own diagnostics explain; no noisy E0603
			}
			if census == nil {
				census = dirCensus(dir, inputs, results)
			}
			complete := census[g.name] == len(g.inputs)
			// The group's name is the implementation's package
			// clause — without it the interface-vs-implementation
			// clause comparison in iface.Check sees an empty name
			// and never reports the mismatch.
			impl := &iface.Package{Name: g.name, Members: map[string]*iface.Member{}}
			for _, r := range g.results {
				impl.Merge(iface.Surface(r.Typed))
			}
			ds := iface.Check(iface.Surface(gomiRes.Typed), impl, complete)
			rep.Diagnostics = append(rep.Diagnostics, ds...)
			if ds.HasError() {
				failGroup(failed, g)
			}
		}

		// Strays: a .gomi is the interface of package <name> iff it
		// is named <name>.gomi — anything else can never be
		// consumed.
		for _, path := range gomis {
			if consumed[path] {
				continue
			}
			declared, sp, src := gomiDecl(path, gomiInputs, inputs, results)
			if src != nil {
				if bc != nil {
					bc.depSink(dir).noteGomi(path, src)
				}
				// The E0604 span points into this file, so its
				// source must join srcs — a discovered stray is
				// not an input and was never registered.
				srcs[path] = src
			}
			if d := strayInterface(path, declared, sp); d != nil {
				rep.Diagnostics = append(rep.Diagnostics, *d)
			}
		}
	}
	return failed
}

// failGroup marks every result of a package group failed so the
// output-writing commands (`gom build`, `gom test`) withhold them —
// the package's interface contract did not hold, so its generated
// code is not a usable artifact.
func failGroup(failed map[*build.Result]bool, g *pkgGroup) {
	for _, r := range g.results {
		failed[r] = true
	}
}

// filepathGomis lists the .gomi files directly inside dir.
func filepathGomis(dir string) []string {
	ms, err := filepath.Glob(filepath.Join(dir, "*.gomi"))
	if err != nil {
		return nil
	}
	slices.Sort(ms)
	return ms
}

// dirCensus counts .gom files per package name in dir: compiled
// inputs contribute their typed package; files that were not inputs
// get parsed for their package clause only (their own diagnostics
// stay out — they were not asked for).
func dirCensus(dir string, inputs []input, results []*build.Result) map[string]int {
	byPath := map[string]string{}
	for i, in := range inputs {
		if in.iface {
			continue
		}
		if r := results[i]; r != nil && r.Typed != nil {
			// Clean so a spelled `pkg/../pkg/a.gom` matches the
			// glob's `pkg/a.gom` — the same file either way.
			byPath[filepath.Clean(in.path)] = r.Typed.Package
		}
	}
	census := map[string]int{}
	ms, err := filepath.Glob(filepath.Join(dir, "*.gom"))
	if err != nil {
		return census
	}
	for _, p := range ms {
		if pkg, ok := byPath[p]; ok {
			census[pkg]++
			continue
		}
		src, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		f, _ := syntax.Parse(src, p)
		if f != nil {
			census[f.PackageName()]++
		}
	}
	return census
}

// gomiDecl reports the package a .gomi file declares and its clause
// span. Input files reuse their compiled result; discovered strays
// get a cheap parse — the file is flagged for its name, not checked.
// The discovered file's bytes come back too, so a diagnostic span
// into it can resolve (the caller registers them in srcs).
func gomiDecl(path string, gomiInputs map[string]int, inputs []input, results []*build.Result) (string, diag.Span, []byte) {
	if idx, ok := gomiInputs[path]; ok {
		r := results[idx]
		if r != nil && r.Typed != nil {
			return r.Typed.Package, r.Typed.PkgSp, nil
		}
		return "", diag.Point(path, 0), nil
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return "", diag.Point(path, 0), nil
	}
	f, _ := syntax.ParseInterface(src, path)
	if f == nil {
		return "", diag.Point(path, 0), src
	}
	var sp diag.Span
	if f.Package != nil {
		sp = f.Package.Span()
	} else {
		sp = diag.Point(path, 0)
	}
	return f.PackageName(), sp, src
}

// missingInterface is the E0601 diagnostic: no <package>.gomi in the
// package's directory.
func missingInterface(g *pkgGroup) diag.Diagnostic {
	want := filepath.Join(g.dir, g.name+".gomi")
	sp := diag.Point(g.inputs[0].path, 0)
	if g.results[0].Typed != nil && g.results[0].Typed.PkgSp.End > 0 {
		sp = g.results[0].Typed.PkgSp
	}
	return diag.Error("E0601",
		fmt.Sprintf("package %s has no interface file %q", g.name, filepath.Base(want))).
		At(sp).
		Set("package", g.name).
		Set("expected", want).
		AddNote("run `gom info` to generate a draft interface")
}

// strayInterface is the E0604 diagnostic for a .gomi that is not its
// directory's <package>.gomi, or nil when it is (unconsumed but
// correctly named — the package's implementation was simply not part
// of this run).
func strayInterface(path, declared string, sp diag.Span) *diag.Diagnostic {
	want := declared + ".gomi"
	if declared == "" || filepath.Base(path) == want {
		return nil
	}
	d := diag.Error("E0604",
		fmt.Sprintf("%s declares package %s but the interface file of package %s is %s",
			filepath.Base(path), declared, declared, want)).
		At(sp).
		Set("file", path).
		Set("package", declared).
		Set("expected", want)
	return &d
}

// compileInput compiles one file with the standard options — the
// seam shared by the check loop and the interface pass's discovery
// of a sibling .gomi.
func compileInput(in input, bc *buildCache, gomi *gomiSourceCache) *build.Result {
	// The interface's own imports are the dir's dependencies too —
	// the .gom compile may never reach them, so they load only
	// here (build-cache dep tracking; nil outside `gom build`).
	var seen *depSeen
	if bc != nil {
		seen = bc.depSink(filepath.Dir(filepath.Clean(in.path)))
		seen.noteMods(filepath.Dir(filepath.Clean(in.path)))
		if in.iface {
			seen.noteGomi(in.path, in.src)
		}
	}
	dir := filepath.Dir(filepath.Clean(in.path))
	glc := &goimport.Config{Dir: dir}
	if seen != nil {
		glc.OnLoad = func(d string, deps []string) {
			seen.noteGoDir(d)
			for _, dep := range deps {
				seen.noteGoDir(dep)
			}
		}
	}
	r, err := build.Compile(build.Input{Path: in.path, Src: in.src, Interface: in.iface},
		compileOptions(in, true, seen, goimport.New(glc), gomi))
	if err != nil {
		return nil
	}
	return r
}

// --- gom info ---

// runInfo implements `gom info [-format F] [-o out] [FILE|DIR ...]`:
// generate or update .gomi interface drafts from the typed
// signatures of the .gom sources (spec section 7.7;
// docs/sketch/2026-11-05-moon-cli-command-structure.md). Sources
// group by directory and package — one draft per package, written
// to <package>.gomi beside the sources only when its contents
// differ. `-o -` prints the draft on stdout and the diagnostic
// stream moves to stderr, keeping the artifact pipeable.
func runInfo(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("info", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of info:

	gom info [flags] [paths]    draft or update <package>.gomi interface files
	                    for the .gom packages under each path
	gom info <name>     print the interface (.gomi) of a stdlib package
	                    given by its importable short name, e.g. "gom info str"
	                    (short names: "gom list"; read-only, no -o needed)
	gom info <Name>     print a synthetic compiler-registered member inspection,
	                    e.g. "gom info Chan" or "gom info Go.Map"; not a valid
	                    .gomi seed (read-only, no -o output file). Names: Chan,
	                    Task, Panic, Ptr, Ref, Array, View, Scope, Go, Go.Map,
	                    Go.Slice, Go.FuncN, Go.funcN, Go.fnN (N=0..3), plus
	                    compiler additions to List/Option/Result

	Use "gom inspect hover|peek-def --loc FILE:LINE:COL --json" for
	exact source-position type and dependency definition inspection.

Flags:`)
		fs.PrintDefaults()
	}
	format := reportFormatFlag(fs)
	out := fs.String("o", "", "output file (single package) or directory; \"-\" for stdout")
	repairPrivate := fs.Bool("repair-private", false, "rewrite stale exact //gom:private claims to the current canonical declaration")
	fs.Bool("positive-only", false, "positive-only regeneration (the default for existing interfaces; kept for script compatibility)")
	dropPrivateClaims := fs.Bool("drop-private-claims", false, "explicitly remove private claims using positive-only regeneration, after verifying the public API is unchanged")
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	if *dropPrivateClaims && *repairPrivate {
		fmt.Fprintf(stderr, "gom info: --drop-private-claims cannot be used with --repair-private\n")
		return diag.ExitInternal
	}
	warnInvalidReportFormatEnv(fs, stderr, fs.Name())
	if err := checkFormat(*format); err != nil {
		fmt.Fprintf(stderr, "gom info: %v\n", err)
		return diag.ExitInternal
	}
	positional := fs.Args()
	registeredNames := gomstd.CompilerRegisteredModuleNames()
	var inspections, registered, ordinary []string
	for _, arg := range positional {
		if _, err := os.Stat(arg); os.IsNotExist(err) {
			if slices.Contains(gomimport.StdlibShortNames(), arg) {
				inspections = append(inspections, arg)
				continue
			}
			if slices.Contains(registeredNames, arg) {
				registered = append(registered, arg)
				continue
			}
		}
		ordinary = append(ordinary, arg)
	}
	if len(registered) > 0 {
		if len(registered) != 1 || len(ordinary) != 0 || len(inspections) != 0 {
			fmt.Fprintf(stderr, "gom info: compiler-registered inspection takes exactly one module name and no file/dir arguments\n")
			return diag.ExitInternal
		}
		if *out != "" && *out != "-" {
			fmt.Fprintf(stderr, "gom info: compiler-registered inspection is synthetic and read-only; omit -o or use -o -\n")
			return diag.ExitInternal
		}
		text, ok := gomstd.RenderCompilerRegisteredModule(registered[0])
		if !ok {
			fmt.Fprintf(stderr, "gom info: no compiler-registered module %q\n", registered[0])
			return diag.ExitInternal
		}
		displayPath := "compiler-registered/" + registered[0]
		rep := diag.Report{Files: []string{displayPath}}
		if _, err := io.WriteString(stdout, text); err != nil {
			rep.Diagnostics = append(rep.Diagnostics,
				outputWriteDiag(err))
		}
		if err := emitReport(stderr, *format, rep, map[string][]byte{displayPath: []byte(text)}, nil); err != nil {
			fmt.Fprintf(stderr, "gom info: %v\n", err)
			return diag.ExitInternal
		}
		return rep.ExitCode()
	}
	if len(inspections) > 0 {
		if len(inspections) != 1 || len(ordinary) != 0 {
			fmt.Fprintf(stderr, "gom info: stdlib short-name inspection takes exactly one short name and no file/dir arguments\n")
			return diag.ExitInternal
		}
		if *out != "" && *out != "-" {
			fmt.Fprintf(stderr, "gom info: stdlib short-name inspection is read-only; omit -o or use -o -\n")
			return diag.ExitInternal
		}
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(stderr, "gom info: %v\n", err)
			return diag.ExitInternal
		}
		loader := gomimport.New(&gomimport.Config{Dir: cwd})
		gomi, err := loader.GomiPath(inspections[0])
		if err != nil {
			fmt.Fprintf(stderr, "gom info: %v\n", err)
			return diag.ExitInternal
		}
		src, err := os.ReadFile(gomi)
		if err != nil {
			fmt.Fprintf(stderr, "gom info: %v\n", err)
			return diag.ExitInternal
		}
		// Stdlib inspection is toolchain-artifact display, not a host
		// file inspection: keep the report path canonical and independent
		// of whether the bytes came from a source checkout or module cache.
		displayPath := "stdlib/" + inspections[0] + "/" + inspections[0] + ".gomi"
		rep := diag.Report{Files: []string{displayPath}}
		if _, err := stdout.Write(src); err != nil {
			rep.Diagnostics = append(rep.Diagnostics,
				outputWriteDiag(err))
		}
		srcs := map[string][]byte{displayPath: src}
		if err := emitReport(stderr, *format, rep, srcs, nil); err != nil {
			fmt.Fprintf(stderr, "gom info: %v\n", err)
			return diag.ExitInternal
		}
		return rep.ExitCode()
	}
	inPaths, err := expandInputs(positional, false)
	if err != nil {
		fmt.Fprintf(stderr, "gom info: %v\n", err)
		return diag.ExitInternal
	}
	inPaths, err = expandPackageSiblingInputs(inPaths)
	if err != nil {
		fmt.Fprintf(stderr, "gom info: %v\n", err)
		return diag.ExitInternal
	}
	inputs, err := readInputs(inPaths)
	if err != nil {
		fmt.Fprintf(stderr, "gom info: %v\n", err)
		return diag.ExitInternal
	}

	// Diagnostics always go to stderr here — stdout is reserved for
	// the draft artifact under -o -, the same split gom fmt makes.
	rep := diag.Report{Files: inputNames(inputs)}
	srcs := map[string][]byte{}

	// Group the inputs into packages: one .gomi describes one
	// package (dir + name), so the draft covers the group's files.
	type grp struct {
		dir   string
		name  string
		srcs  []iface.Source
		erred bool
	}
	groups := map[string]*grp{}
	var order []string
	for _, in := range inputs {
		noteInputSource(srcs, in)
	}
	results, gomi, err := compileInputs(inputs, true, nil, "", nil)
	if err != nil {
		fmt.Fprintf(stderr, "gom info: %v\n", err)
		return diag.ExitInternal
	}
	for i, r := range results {
		rep.Diagnostics = append(rep.Diagnostics, r.Diagnostics...)
		if r.Typed == nil {
			continue
		}
		in := inputs[i]
		key := canonicalPackageDirKey(filepath.Dir(in.path)) + "\x00" + r.Typed.Package
		g := groups[key]
		if g == nil {
			g = &grp{dir: filepath.Dir(in.path), name: r.Typed.Package}
			groups[key] = g
			order = append(order, key)
		}
		g.srcs = append(g.srcs, iface.Source{AST: r.File, Typed: r.Typed})
		if r.Diagnostics.HasError() {
			g.erred = true
		}
	}

	if *out == "-" && len(order) != 1 {
		fmt.Fprintf(stderr, "gom info: -o - prints one interface; %d packages were given\n", len(order))
		return diag.ExitInternal
	}
	if *out != "" && *out != "-" && len(order) > 1 && !isDirFlag(*out) {
		fmt.Fprintf(stderr, "gom info: -o %s names a file, but %d packages were given\n", *out, len(order))
		return diag.ExitInternal
	}

	var writeErrs []error
	outputPath := func(g *grp) string {
		if *out != "" && *out != "-" {
			if isDirFlag(*out) {
				return filepath.Join(strings.TrimSuffix(*out, "/"), g.name+".gomi")
			}
			return *out
		}
		return filepath.Join(g.dir, g.name+".gomi")
	}
	planned := map[string]string{}
	for _, key := range order {
		g := groups[key]
		if g.erred {
			continue
		}
		dst := outputPath(g)
		if first, ok := planned[dst]; ok {
			writeErrs = append(writeErrs, fmt.Errorf("%s: drafts for packages in %s and %s have the same output path", dst, first, g.dir))
		} else {
			planned[dst] = g.dir
		}
	}
	hasOutputCollision := len(writeErrs) > 0
	for _, key := range order {
		if hasOutputCollision {
			break
		}
		g := groups[key]
		if g.erred {
			continue // a broken source has no meaningful draft
		}
		dst := outputPath(g)
		// A `//gom:mutable` directive names the author's claim
		// about an impl-invisible type — nothing in the .gom
		// sources re-derives it. Extern `//gom:noescape` and
		// `//gom:result-notaint` directives are author claims
		// for the same reason. The interface being overwritten
		// seeds those directive lines when it exists; a first
		// output outside the package directory falls back to the canonical interface.
		// Ordinary declarations are re-inferred from their bodies.
		canonicalPriorPath := filepath.Join(g.dir, g.name+".gomi")
		priorPath := canonicalPriorPath
		priorIsCanonical := true
		if *out != "" && *out != "-" {
			// Package identity is directory identity in Go. A same-named
			// .gomi elsewhere is still another package, so its author-
			// maintained escape guarantees must not seed this one.
			if _, err := os.Stat(dst); err == nil && samePackageDir(dst, g.dir) {
				priorPath = dst
				priorIsCanonical = sameExistingFile(priorPath, canonicalPriorPath)
			} else {
				priorIsCanonical = false
			}
		}
		var prior []byte
		var priorSurface *iface.Package
		priorFound := false
		invalidPositivePrior := false
		if b, err := os.ReadFile(priorPath); err == nil {
			priorFound = true
			prior = b
			// The seed itself is a main-module interface artifact even
			// when nothing imports it during this run; unknown metadata in
			// it is actionable locally and must not wait for a dependency
			// compile to be noticed.
			rep.Diagnostics = append(rep.Diagnostics, diag.ScanUnknownGomDirectives(prior, priorPath)...)
			srcs[priorPath] = prior
			if r := compileInput(input{path: priorPath, src: prior, iface: true}, nil, gomi); r != nil {
				if r.Diagnostics.HasError() {
					rep.Diagnostics = append(rep.Diagnostics, r.Diagnostics...)
				} else {
					for _, d := range r.Diagnostics {
						if d.Code == "W0009" || d.Code == "W0010" || d.Code == "W0011" {
							rep.Diagnostics = append(rep.Diagnostics, d)
						}
					}
				}
				if r.Typed != nil && !r.Diagnostics.HasError() {
					priorSurface = iface.Surface(r.Typed)
				}
			}
			if !*dropPrivateClaims && (priorSurface == nil || priorIsCanonical && priorSurface.Name != g.name) {
				invalidPositivePrior = true
			}
		}
		if invalidPositivePrior {
			rep.Diagnostics = append(rep.Diagnostics,
				diag.Error("E0610", "positive-only regeneration cannot verify the existing interface — the update stopped").
					At(diag.Point(priorPath, 0)).
					Set("reason", "invalid_prior_interface"))
			continue
		}
		var draft []byte
		var droppedPrivate []iface.DroppedPrivateClaim
		var privateConflicts []iface.PrivateReferenceConflict
		var contractViolations []iface.PositiveContractViolation
		if *dropPrivateClaims {
			draft, droppedPrivate, privateConflicts, contractViolations = iface.DraftWithPriorSurfaceMigrationFindings(g.srcs, prior, priorSurface)
		} else {
			draft, droppedPrivate, privateConflicts, contractViolations = iface.DraftWithPriorSurfacePositiveOnlyFindings(g.srcs, prior, priorSurface, *repairPrivate)
		}
		for _, dropped := range droppedPrivate {
			code := diag.Code("W0005")
			message := "stale private claim for `" + dropped.Name + "` — the implementation declaration changed, so the member returned to the draft public surface"
			if !*dropPrivateClaims {
				message = "stale private claim for `" + dropped.Name + "` — the implementation declaration changed, but positive-only regeneration kept the member hidden"
			}
			if dropped.Repaired {
				message = "stale private claim for `" + dropped.Name + "` — repaired to the current canonical declaration"
			}
			if dropped.ContradictsPublic {
				code = "W0006"
				message = "contradictory private claim for `" + dropped.Name + "` — the explicit public declaration won, so the claim was dropped"
			}
			d := diag.Warning(code, message).
				At(diag.Point(priorPath, dropped.Offset)).
				Set("member", dropped.Name).
				Set("claim", dropped.Text).
				Set("declaration", dropped.Declaration)
			rep.Diagnostics = append(rep.Diagnostics, d)
		}
		for _, conflict := range privateConflicts {
			d := diag.Error("E0006", "existing public member `"+conflict.Member+"` references private type `"+conflict.Reference+"` — regeneration stopped because the interface would not typecheck").
				At(conflict.Span).
				Set("member", conflict.Member).
				Set("reference", conflict.Reference)
			rep.Diagnostics = append(rep.Diagnostics, d)
		}
		for _, violation := range contractViolations {
			d := diag.Error("E0610", "positive-only regeneration cannot preserve public member `"+violation.Member+"` — the update stopped").
				Set("member", violation.Member).
				Set("reason", violation.Reason)
			if violation.Span.File != "" {
				d = d.At(violation.Span)
			} else {
				d = d.At(diag.Point(priorPath, violation.Offset))
			}
			rep.Diagnostics = append(rep.Diagnostics, d)
		}
		migrationFailed := false
		if *dropPrivateClaims && len(privateConflicts) == 0 && len(contractViolations) == 0 {
			var migrationDiffs []iface.SurfaceDifference
			if !priorFound {
				migrationDiffs = append(migrationDiffs, iface.SurfaceDifference{Reason: "missing_prior_interface"})
			} else if priorSurface == nil {
				migrationDiffs = append(migrationDiffs, iface.SurfaceDifference{Reason: "prior_interface_unverified"})
			} else {
				migrated := compileInput(input{path: priorPath, src: draft, iface: true}, nil, gomi)
				if migrated != nil && migrated.Diagnostics.HasError() {
					rep.Diagnostics = append(rep.Diagnostics, migrated.Diagnostics...)
				}
				if migrated == nil || migrated.Typed == nil || migrated.Diagnostics.HasError() {
					migrationDiffs = append(migrationDiffs, iface.SurfaceDifference{Reason: "migrated_interface_unverified"})
				} else {
					migrationDiffs = iface.SurfaceDifferences(priorSurface, iface.Surface(migrated.Typed))
					migrationDiffs = append(migrationDiffs, iface.MetadataDifferences(prior, draft)...)
				}
			}
			for _, diff := range migrationDiffs {
				migrationFailed = true
				d := diag.Error("E0611", "private claim migration cannot verify an identical public API — the update stopped").
					Set("reason", diff.Reason)
				if diff.Member != "" {
					d = d.Set("member", diff.Member)
				}
				sp := diag.Point(priorPath, 0)
				if diff.Member != "" && priorSurface != nil {
					if m := priorSurface.Members[diff.Member]; m != nil && m.Sp.File != "" {
						sp = m.Sp
					}
				}
				if priorFound {
					d = d.At(sp)
				}
				rep.Diagnostics = append(rep.Diagnostics, d)
			}
			if !migrationFailed && priorFound && iface.HasPrivateClaims(prior) {
				rep.Diagnostics = append(rep.Diagnostics,
					diag.Warning("W0008", "private claims were dropped — regenerate this package only with a toolchain that supports positive-only interface regeneration").
						At(diag.Point(priorPath, 0)).
						Set("required_feature", "positive-only default regeneration and --drop-private-claims").
						Set("insufficient_release", "v0.1.1"))
			}
		}
		if len(privateConflicts) > 0 || len(contractViolations) > 0 || migrationFailed {
			continue
		}
		if *out == "-" {
			if _, err := stdout.Write(draft); err != nil {
				writeErrs = append(writeErrs, fmt.Errorf("stdout: %w", err))
			}
			continue
		}
		if same, err := fileEquals(dst, draft); err != nil {
			writeErrs = append(writeErrs, fmt.Errorf("%s: %w", dst, err))
			continue
		} else if same {
			continue // write only on change
		}
		if err := writeFile(dst, draft); err != nil {
			writeErrs = append(writeErrs, fmt.Errorf("%s: %w", dst, err))
			continue
		}
		rep.Outputs = append(rep.Outputs, dst)
	}
	for _, e := range writeErrs {
		rep.Diagnostics = append(rep.Diagnostics,
			outputWriteDiag(e))
	}
	if err := emitReport(stderr, *format, rep, srcs, gomi); err != nil {
		fmt.Fprintf(stderr, "gom info: %v\n", err)
		return diag.ExitInternal
	}
	return rep.ExitCode()
}

// expandPackageSiblingInputs completes each .gom input to its package's
// direct sibling .gom files. A .gomi is package-wide: drafting from one
// file only would silently erase the public members its siblings declare.
func expandPackageSiblingInputs(paths []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, p := range paths {
		if !strings.HasSuffix(p, ".gom") {
			add(p)
			continue
		}
		// Resolve symlinks in the containing directory, but not in the
		// file name itself. filepath.Dir cleans `link/../pkg` before the
		// kernel would resolve `link`, while a symlinked source file still
		// belongs to the package directory containing the link.
		dir, base := filepath.Split(p)
		if dir == "" {
			dir = "."
		}
		if realDir, err := filepath.EvalSymlinks(dir); err == nil {
			p = filepath.Join(realDir, base)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		entries, err := os.ReadDir(filepath.Dir(p))
		if err != nil {
			if os.IsNotExist(err) {
				add(p)
				continue
			}
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".gom") {
				continue
			}
			m := filepath.Join(filepath.Dir(p), entry.Name())
			st, err := os.Stat(m)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return nil, err
			}
			if st.IsDir() {
				continue
			}
			add(m)
		}
	}
	return out, nil
}

// sameExistingFile reports whether two existing paths name the same file,
// including unclean spellings, symlinks, and hard links. The raw spelling is
// still used for display; this identity decides whether overwriting the path
// would overwrite the canonical interface itself.
func sameExistingFile(a, b string) bool {
	ainfo, err := os.Stat(a)
	if err != nil {
		return false
	}
	binfo, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(ainfo, binfo)
}

// canonicalPackageDirKey makes directory identity stable across relative,
// absolute, and symlinked spellings. The displayed/input path keeps its
// original spelling; this key is only for deciding whether two inputs are
// in one package directory.
func canonicalPackageDirKey(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return filepath.Clean(dir)
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	return abs
}

// samePackageDir reports whether path sits in the package directory.
// Symlinked spellings of the same directory count as the same package;
// a same-named package in another directory does not.
func samePackageDir(path, dir string) bool {
	absPath, pathErr := filepath.Abs(path)
	absDir, dirErr := filepath.Abs(dir)
	if pathErr != nil || dirErr != nil {
		return false
	}
	if real, err := filepath.EvalSymlinks(absPath); err == nil {
		absPath = real
	}
	if real, err := filepath.EvalSymlinks(absDir); err == nil {
		absDir = real
	}
	return filepath.Dir(absPath) == absDir
}

// isDirFlag reports whether the -o argument names a directory —
// an existing one, or the trailing-slash convention.
func isDirFlag(out string) bool {
	if strings.HasSuffix(out, "/") || strings.HasSuffix(out, string(filepath.Separator)) {
		return true
	}
	st, err := os.Stat(out)
	return err == nil && st.IsDir()
}

// fileEquals reports whether path exists with exactly src's
// contents — the write-if-different check.
func fileEquals(path string, src []byte) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return string(b) == string(src), nil
}

package build

import (
	"bytes"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/codegen"
	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/gomdirective"
	"github.com/podhmo/gom/internal/lower"
	"github.com/podhmo/gom/internal/pattern"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
)

// Input is one source file handed to Compile.
type Input struct {
	// Path is the name diagnostics attach to — a slash-separated path
	// as the user refers to the file.
	Path string
	// LinePath is the source name written to generated Go `//line`
	// directives. Empty means Path. Keeping it separate from Path lets
	// diagnostics preserve the user's spelling while generated artifacts
	// carry an invocation-independent output-relative name.
	LinePath string
	// Src is the file's contents.
	Src []byte
	// Interface marks the input as a .gomi interface file — parsed
	// with syntax.ParseInterface instead of syntax.Parse. A Path
	// ending in ".gomi" implies Interface.
	Interface bool
}

// IsInterfaceFile reports whether path names a .gomi interface file.
func IsInterfaceFile(path string) bool {
	return strings.HasSuffix(path, ".gomi")
}

// inputPathDiags rejects control characters and invalid UTF-8 in the
// input paths before anything consumes them: Path is written verbatim
// into //line operands (gen.line writes sp.File into a //gomsrc
// sentinel), diagnostic spans and JSON output — a '\n' would split an
// emitted line and inject a directive, and undecodable bytes would leak
// into the generated file. The check lives at the driver boundary so
// library callers get the same guard as the CLI. The first failing
// gate wins, matching the per-input error boundary.
func inputPathDiags(in Input) diag.List {
	if ds := pathDiags(in.Path); len(ds) > 0 {
		return ds
	}
	if in.LinePath != "" && in.LinePath != in.Path {
		if ds := pathDiags(in.LinePath); len(ds) > 0 {
			return ds
		}
	}
	if d := platformFileDiag(in.Path); d != nil {
		return diag.List{*d}
	}
	if d := internalTestFileDiag(in.Path); d != nil {
		return diag.List{*d}
	}
	return nil
}

// Options configures Compile by forwarding the phases' own extension
// points — the driver interprets none of them (see
// docs/decisions/2026-11-02-build-driver.md). The zero value compiles
// a self-contained file: every import reports E0203 and only the
// builtin scope supplies signatures. cmd/gom wires the real
// implementations — one internal/goimport.Loader fills Loader, Sigs
// and Lower.GoSig.
type Options struct {
	// Loader resolves imported packages for resolve (nil: every
	// import reports E0203).
	Loader resolve.Loader
	// Modules injects builtin-scope module member tables
	// (resolve.Config.Modules).
	Modules map[string]map[string]*resolve.Symbol
	// ImportableModules injects importable module short names and
	// canonical paths for unresolved-module typo candidates
	// (resolve.Config.ImportableModules).
	ImportableModules map[string]string
	// Sigs supplies signatures of symbols the file does not declare
	// (nil: builtins only).
	Sigs check.SignatureSource
	// Exports reports the member names the input's package
	// publishes through its .gomi (spec section 5): declarations
	// whose names appear emit capitalized Go identifiers, the rest
	// stay unexported. The hook is consulted once per compile —
	// after checking, when the package name is known — with the
	// input's directory and declared package name. Nil: nothing is
	// exported (the package-main behavior; package main itself is
	// never consulted).
	Exports func(dir, pkg string) map[string]bool
	// AbstractTypes reports the type names the input package's .gomi
	// declares abstractly (bare `type T` — spec section 7). It has the
	// same consultation contract as Exports. Nil: no type is
	// interface-abstract.
	AbstractTypes func(dir, pkg string) map[string]bool
	// SelfImportPath is the Go import path the input's own output
	// package occupies — the input's directory rendered relative to
	// the main module (gomimport's EntryPath answers it). References
	// into that path emit unqualified identifiers: a package never
	// imports itself, so generated code cannot self-import. Empty
	// for inputs outside a module.
	SelfImportPath string
	// Lower supplies the lowering oracles (Types, FuncArity, GoSig).
	// The Lines hook is per-file and is always set by Compile from
	// the input's own source.
	Lower *lower.Env
	// Pattern configures the pattern check. Its Resolver defaults to
	// a resolver over the input's source; set it to cover other
	// sources too.
	Pattern *pattern.Options

	// CheckOnly stops the pipeline after the pattern check: no
	// lowering, no code generation (gom check, spec section 12). It
	// is implied for interface inputs.
	CheckOnly bool

	// IgnoreUnknownDirectives suppresses //gom: metadata diagnostics:
	// W0004 for unknown heads plus the placement/payload warnings of
	// known directives. External dependency interfaces set this for
	// forward compatibility; main-module sources leave it false.
	IgnoreUnknownDirectives bool
}

// Result is the output of compiling one file: every diagnostic the
// pipeline produced plus the phase artifacts the run reached —
// artifacts of phases that did not run are nil, which is also what
// `gom dump -phase=X` inspects.
type Result struct {
	// Diagnostics is every diagnostic produced, in pipeline order —
	// callers sort with diag.List.Sort for output.
	Diagnostics diag.List

	// Interface reports whether the input was a .gomi file.
	Interface bool

	// File is the parsed surface AST (always set once parsing ran).
	File *syntax.File
	// Resolved is the name-resolved AST (nil if parsing failed).
	Resolved *resolve.Resolved
	// Typed is the typed AST (nil if the run stopped before check,
	// or check was not reached).
	Typed *check.File
	// Core is the lowered Core IR (nil in CheckOnly mode and on
	// interface inputs).
	Core *core.File
	// Output is the generated Go source (nil when the run did not
	// reach codegen).
	Output *codegen.Output
	// EmitNames is the emitted package-scope name listing codegen
	// produced — kept on the result even when Output is withheld
	// (an emit error like E0608), so `gom dump -phase=emit` still
	// reports the names behind a collision.
	EmitNames []codegen.EmitName

	// Cached marks a result synthesized by the driver's incremental
	// build cache (cmd/gom): the package's manifest still held, so
	// no compile ran — every field above stays nil and the
	// recorded outputs stand as already written.
	Cached bool
}

// Compile drives one file through the pipeline:
// parse → resolve → check → pattern → lower → codegen.
//
// Error boundaries (docs/decisions/2026-11-02-build-driver.md): a
// phase runs only when every diagnostic emitted so far is below error
// severity — downstream phase contracts all require error-free input
// (an errored check.File can crash pattern; lowering reports
// contract-gap diagnostics that would turn user errors into
// compiler-bug-looking output). Interface (.gomi) inputs stop after
// check: their declarations have no bodies for the expression-level
// phases to analyze.
//
// Diagnostics aggregate across the phases in pipeline order. A nil
// error means the pipeline completed what was asked; a non-nil error
// is an internal failure — codegen rejecting a validated Core file or
// producing ungofmtable source — which the driver surfaces as exit
// code 2 (diag.ExitInternal).
func Compile(in Input, opts *Options) (*Result, error) {
	var o Options
	if opts != nil {
		o = *opts
	}
	r := &Result{Interface: in.Interface || IsInterfaceFile(in.Path)}
	defer func() { r.Diagnostics = dedupDiagnostics(r.Diagnostics) }()

	if ds := inputPathDiags(in); len(ds) > 0 {
		r.Diagnostics = append(r.Diagnostics, ds...)
		return r, nil
	}

	// `//gom:allow` directives: the file's relaxable-code set demotes
	// matching error diagnostics to warnings below; unusable entries
	// report W0003 now (spec section 12).
	allow, wdiags := diag.ScanAllow(in.Src, in.Path)
	allows := map[string]map[diag.Code]bool{in.Path: allow}
	if !o.IgnoreUnknownDirectives {
		wdiags = append(wdiags, diag.ScanUnknownGomDirectives(in.Src, in.Path)...)
	}
	wdiags = diag.DemoteAllowed(wdiags, allows)
	r.Diagnostics = append(r.Diagnostics, wdiags...)

	parse := syntax.Parse
	if r.Interface {
		parse = syntax.ParseInterface
	}
	f, diags := parse(in.Src, in.Path)
	r.File = f
	diags = diag.DemoteAllowed(diags, allows)
	r.Diagnostics = append(r.Diagnostics, diags...)
	if diags.HasError() {
		return r, nil
	}
	if !o.IgnoreUnknownDirectives {
		udiags := gomdirective.Validate(in.Src, in.Path, r.Interface, f)
		udiags = diag.DemoteAllowed(udiags, allows)
		r.Diagnostics = append(r.Diagnostics, udiags...)
	}

	res, diags := resolve.File(f, resolveConfig(&o))
	r.Resolved = res
	diags = diag.DemoteAllowed(diags, allows)
	r.Diagnostics = append(r.Diagnostics, diags...)
	upstreamFailed := diags.HasError()

	tf, diags := check.Check(res, o.Sigs)
	r.Typed = tf
	diags = diag.DemoteAllowed(diags, allows)
	r.Diagnostics = append(r.Diagnostics, diags...)
	upstreamFailed = upstreamFailed || diags.HasError()
	// Interface files declare signatures without bodies, so the
	// phases below — which all analyze expressions — do not run on
	// them; checking the declarations is where they stop.
	if r.Interface {
		return r, nil
	}

	po := pattern.Options{Resolver: diag.NewMapResolver(map[string][]byte{in.Path: in.Src})}
	if o.Pattern != nil {
		if o.Pattern.Resolver != nil {
			po.Resolver = o.Pattern.Resolver
		}
		po.MaxCounterexamples = o.Pattern.MaxCounterexamples
		po.Decls = append(po.Decls, o.Pattern.Decls...)
	}
	var siblings []check.Decl
	if ts, ok := o.Sigs.(check.TypeDeclSource); ok {
		for _, td := range ts.TypeDecls() {
			siblings = append(siblings, td)
		}
	}
	po.Decls = append(po.Decls, siblings...)
	diags = pattern.CheckFile(tf, po)
	diags = diag.DemoteAllowed(diags, allows)
	r.Diagnostics = append(r.Diagnostics, diags...)
	if diags.HasError() || o.CheckOnly || upstreamFailed {
		return r, nil
	}
	testsMode := o.Lower != nil && o.Lower.Tests
	if tf.TestOnly && !testsMode {
		// A `_test.gom` file is checked with the package but has no
		// production output under gom build.
		return r, nil
	}

	le := lower.Env{Lines: diag.NewLineIndex(in.Src), Siblings: siblings}
	if o.Lower != nil {
		le = *o.Lower
		le.Lines = diag.NewLineIndex(in.Src)
		le.Siblings = siblings
	}
	le.ArtifactPath = in.LinePath
	if le.ArtifactPath == "" {
		le.ArtifactPath = in.Path
	}
	applyInterfaceSurface(&le, &o, filepath.Dir(in.Path), tf.Package)
	coref, ldiags := lower.File(tf, &le)
	coref.SelfImportPath = o.SelfImportPath
	r.Core = coref
	ldiags = diag.DemoteAllowed(ldiags, allows)
	r.Diagnostics = append(r.Diagnostics, ldiags...)
	// Package initialization and @tailrec's mutual recursion are
	// properties of the unit, not of one file — the residual-cycle
	// checks run over the unit's lowered Core files, and a one-file
	// unit is the degenerate case.
	udiags := lower.CheckInitCycles([]*core.File{coref})
	udiags = diag.DemoteAllowed(udiags, allows)
	r.Diagnostics = append(r.Diagnostics, udiags...)
	tdiags := lower.CheckTailRecMutual([]*core.File{coref})
	tdiags = diag.DemoteAllowed(tdiags, allows)
	r.Diagnostics = append(r.Diagnostics, tdiags...)
	if diag.List(ldiags).HasError() || diag.List(udiags).HasError() ||
		diag.List(tdiags).HasError() {
		return r, nil
	}

	out, err := codegen.File(coref, in.Src)
	if err != nil {
		return r, err
	}
	retargetOutputLines(out, in.Path, in.LinePath)
	// Emitted-name collision diagnostics attach to the output, not
	// the pipeline's error path — but a verbatim double-claim
	// (E0608) means the generated package cannot compile, so an
	// emit error withholds the output like any other failure. The
	// name listing survives on EmitNames either way: the withheld
	// output is exactly where `gom dump -phase=emit` looks for the
	// names behind the collision.
	r.Diagnostics = append(r.Diagnostics, diag.DemoteAllowed(out.Diags, allows)...)
	r.EmitNames = out.EmitNames
	if !diag.List(out.Diags).HasError() {
		r.Output = out
	}
	return r, nil
}

// retargetOutputLines rewrites the artifact-facing source name in a
// generated output. Diagnostics and typed-AST spans keep Input.Path; the
// line directives use LinePath; anchor spans keep Input.Path, and the CLI
// registers LinePath as an alias when folding Go tool positions back.
func retargetOutputLines(out *codegen.Output, from, to string) {
	if out == nil || to == "" || to == from {
		return
	}
	out.Source = rewriteLineFile(out.Source, from, to)
	if out.TestSource != nil {
		out.TestSource = rewriteLineFile(out.TestSource, from, to)
	}
}

func rewriteLineFile(src []byte, from, to string) []byte {
	prefix := []byte("//line " + from + ":")
	if !bytes.Contains(src, prefix) {
		return src
	}
	var out bytes.Buffer
	out.Grow(len(src))
	for len(src) > 0 {
		var line []byte
		nl := bytes.IndexByte(src, '\n')
		if nl >= 0 {
			line, src = src[:nl], src[nl+1:]
		} else {
			line, src = src, nil
		}
		if bytes.HasPrefix(line, prefix) {
			out.WriteString("//line " + to + ":")
			out.Write(line[len(prefix):])
		} else {
			out.Write(line)
		}
		if nl >= 0 {
			out.WriteByte('\n')
		}
	}
	return out.Bytes()
}

// applyInterfaceSurface wires the input package's .gomi visibility
// facts into lowering. Exports decides the exported/private spelling
// of every declaration kind; AbstractTypes decides whether a sum
// type's implementation variants may remain exported. Package main has
// no interface surface and keeps the zero (private, transparent)
// answer.
func applyInterfaceSurface(le *lower.Env, o *Options, dir, pkg string) {
	if pkg == "main" {
		return
	}
	if o.Exports != nil {
		exports := o.Exports(dir, pkg)
		if len(exports) > 0 {
			base := le.Exported
			le.Exported = func(sym *resolve.Symbol) bool {
				if sym.Package == "" && exports[sym.Name] {
					return true
				}
				return base != nil && base(sym)
			}
		}
	}
	if o.AbstractTypes != nil {
		abstract := o.AbstractTypes(dir, pkg)
		if len(abstract) > 0 {
			base := le.TypeAbstract
			le.TypeAbstract = func(sym *resolve.Symbol) bool {
				if sym.Package == "" && abstract[sym.Name] {
					return true
				}
				return base != nil && base(sym)
			}
		}
	}
}

// resolveConfig builds the resolver configuration of a compile:
// the package loader and builtin-module tables pass through, and a
// loader that also publishes constructor field and per-type
// constructor tables (the .gomi reader's CtorFieldsOf / CtorsOf)
// fills the matching hooks — `{ name = pat }` fields and `~label:`
// arguments of imported-variant patterns, and the `pkg.Type.Ctor`
// qualified spelling, resolve against them.
func resolveConfig(o *Options) *resolve.Config {
	c := &resolve.Config{Loader: o.Loader, Modules: o.Modules, ImportableModules: o.ImportableModules}
	if cf, ok := o.Loader.(resolve.CtorFieldSource); ok {
		c.CtorFields = cf.CtorFieldsOf
	}
	if cs, ok := o.Loader.(resolve.CtorSource); ok {
		c.Ctors = cs.CtorsOf
	}
	return c
}

// pathDiags is the driver-boundary path guard of Compile, in
// distributable form: nil when the path is safe to write into
// diagnostics and generated output.
func pathDiags(path string) diag.List {
	if !utf8.ValidString(path) {
		return diag.List{
			diag.Error("E0002", "input path is not valid UTF-8").
				Set("path", path),
		}
	}
	if i := strings.IndexFunc(path, unicode.IsControl); i >= 0 {
		return diag.List{
			diag.Error("E0002", "input path contains a control character").
				Set("path", path).
				Set("offset", i),
		}
	}
	return nil
}

// platformFileDiag implements the platform-constrained file name
// rejection of docs/decisions/2026-12-03-platform-constrained-gom-files.md:
// a .gom input whose base name ends in a Go build-constraint suffix
// ("_GOOS" / "_GOARCH" / "_GOOS_GOARCH") is refused, because gom
// compiles every sibling .gom into one package unit unconditionally
// while the generated Go file would carry the constraint. The mirror
// Go semantics live in go/build's goodOSArchFile: only the trailing
// name elements count, matched against the known GOOS/GOARCH values —
// a suffix outside the known lists (value_helper.gom) is not a
// constraint and compiles normally.
func platformFileDiag(path string) *diag.Diagnostic {
	if IsInterfaceFile(path) || !strings.HasSuffix(path, ".gom") {
		return nil
	}
	base := strings.TrimSuffix(filepath.Base(path), ".gom")
	if tag := platformConstraintTag(base); tag != "" {
		d := diag.Error("E0004", "platform-constrained file name `"+filepath.Base(path)+"` — write the platform-specific implementation in Go backing an @extern declaration").
			At(diag.Point(path, 0)).
			Set("path", path).
			Set("tag", tag)
		return &d
	}
	return nil
}

// internalTestFileDiag reserves the compiler-owned internal test-output
// namespace. `gom test` writes the test half of `foo.gom` as
// `foo__internal_test.go`; accepting `foo__internal_test.gom` would make
// the user's natural output path collide with that compiler-owned file.
func internalTestFileDiag(path string) *diag.Diagnostic {
	if IsInterfaceFile(path) || !strings.HasSuffix(path, ".gom") {
		return nil
	}
	base := strings.TrimSuffix(filepath.Base(path), ".gom")
	if !strings.HasSuffix(base, "__internal_test") {
		return nil
	}
	d := diag.Error("E0005", "reserved test output file name `"+filepath.Base(path)+"` — the compiler owns the `__internal_test.go` output namespace; rename the test source").
		At(diag.Point(path, 0)).
		Set("path", path)
	return &d
}

// platformConstraintTag reports the build-constraint tag a Go file
// named base+".go" would carry, mirroring go/build: the trailing
// underscore-separated elements of the base name, where the final
// element is a known GOOS or GOARCH (a trailing GOOS_GOARCH pair ends
// in a GOARCH and is covered by the same check). Returns "" when the
// name carries no constraint.
func platformConstraintTag(base string) string {
	l := strings.Split(base, "_")
	if len(l) < 2 {
		return ""
	}
	last := l[len(l)-1]
	if knownGOOS[last] || knownGOARCH[last] {
		return last
	}
	return ""
}

// knownGOOS and knownGOARCH mirror the name lists go/build matches
// file-name constraints against. Values Go drops stop being produced
// by the toolchain but stay valid constraints in older files, so the
// historical values stay listed.
var knownGOOS = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true,
	"freebsd": true, "illumos": true, "ios": true, "js": true,
	"linux": true, "netbsd": true, "openbsd": true, "plan9": true,
	"solaris": true, "wasip1": true, "windows": true,
}

var knownGOARCH = map[string]bool{
	"386": true, "amd64": true, "amd64p32": true, "arm": true,
	"arm64": true, "arm64be": true, "armbe": true, "loong64": true,
	"mips": true, "mips64": true, "mips64le": true, "mips64p32": true,
	"mips64p32le": true, "mipsle": true, "ppc": true, "ppc64": true,
	"ppc64le": true, "riscv": true, "riscv64": true, "s390": true,
	"s390x": true, "sparc": true, "sparc64": true, "wasm": true,
}

// dedupDiagnostics drops exact repeats of the same diagnostic. With
// cross-phase recovery a later phase can re-report a namespace error
// the resolver already owns (check keeps those paths total for
// hand-built inputs); the repeated object carries no new information.
func dedupDiagnostics(ds []diag.Diagnostic) []diag.Diagnostic {
	type key struct {
		code    diag.Code
		sev     diag.Severity
		message string
		span    diag.Span
	}
	seen := make(map[key]bool, len(ds))
	out := ds[:0]
	for _, d := range ds {
		k := key{code: d.Code, sev: d.Severity, message: d.Message, span: d.Span}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, d)
	}
	return out
}

// spread attributes each diagnostic to the result whose path its
// span names; a diagnostic with no matching — or no — span attaches
// to first. Unit-level diagnostics carry the span of the file they
// concern, so this keeps per-file Diagnostics honest.
func spread(first *Result, byPath map[string]*Result, ds diag.List) {
	for _, d := range ds {
		if r := byPath[d.Span.File]; r != nil {
			r.Diagnostics = append(r.Diagnostics, d)
			continue
		}
		first.Diagnostics = append(first.Diagnostics, d)
	}
}

// CompileFiles drives the .gom files of one package through the
// pipeline as a unit — the package-granular form of Compile
// (docs/decisions/2026-11-05-package-compilation-unit.md). Results
// come back one per input, in input order.
//
// Interface (.gomi) inputs are not part of the unit — an interface
// file has its own scope and stops after check — so each compiles
// singly through Compile while the implementation files of the batch
// share one package scope: a top-level name one file declares is
// visible in the others, a duplicate across files is E0202, and
// conflicting package clauses are E0605.
//
// The unit boundary covers the phases whose state is shared. Parse
// errors still gate the batch (a failed sibling would leave the package
// scope incomplete), while resolve/check continue on their best-effort
// trees so independent diagnostics survive. From pattern on the phases
// are per-file again — each file's env is the shared one plus the
// unit's other declarations — but any upstream error still withholds
// lowering and output for the whole unit.
func CompileFiles(ins []Input, opts *Options) ([]*Result, error) {
	if len(ins) == 0 {
		return nil, nil
	}
	var o Options
	if opts != nil {
		o = *opts
	}
	results := make([]*Result, len(ins))
	defer func() {
		for _, r := range results {
			if r != nil {
				r.Diagnostics = dedupDiagnostics(r.Diagnostics)
			}
		}
	}()

	// Partition: interface files compile singly.
	var impl []int
	for i, in := range ins {
		if in.Interface || IsInterfaceFile(in.Path) {
			r, err := Compile(in, opts)
			if err != nil {
				return nil, err
			}
			results[i] = r
			continue
		}
		results[i] = &Result{}
		impl = append(impl, i)
	}
	if len(impl) == 0 {
		return results, nil
	}
	byPath := make(map[string]*Result, len(impl))
	for _, i := range impl {
		byPath[ins[i].Path] = results[i]
	}
	if len(impl) == 1 {
		// A one-file unit is the single-file pipeline — the shared
		// scope just has no siblings to share with.
		r, err := Compile(ins[impl[0]], opts)
		if err != nil {
			return nil, err
		}
		results[impl[0]] = r
		return results, nil
	}

	// `//gom:allow` directives per implementation file — unusable
	// entries report W0003 (spec section 12).
	allows := make(map[string]map[diag.Code]bool, len(impl))
	for _, i := range impl {
		allow, wdiags := diag.ScanAllow(ins[i].Src, ins[i].Path)
		allows[ins[i].Path] = allow
		if !o.IgnoreUnknownDirectives {
			wdiags = append(wdiags, diag.ScanUnknownGomDirectives(ins[i].Src, ins[i].Path)...)
		}
		wdiags = diag.DemoteAllowed(wdiags, allows)
		results[i].Diagnostics = append(results[i].Diagnostics, wdiags...)
	}

	// Parse every implementation file. The unit's next phase runs
	// only when every file parsed: a failed sibling would leave the
	// package scope incomplete and cascade E0201s through the rest.
	files := make([]*syntax.File, 0, len(impl))
	failed := false
	for _, i := range impl {
		in := ins[i]
		r := results[i]
		if ds := inputPathDiags(in); len(ds) > 0 {
			r.Diagnostics = append(r.Diagnostics, ds...)
			failed = true
			continue
		}
		f, diags := syntax.Parse(in.Src, in.Path)
		r.File = f
		diags = diag.DemoteAllowed(diags, allows)
		r.Diagnostics = append(r.Diagnostics, diags...)
		files = append(files, f)
		if diags.HasError() {
			failed = true
		}
	}
	if failed {
		return results, nil
	}
	if !o.IgnoreUnknownDirectives {
		for k, f := range files {
			udiags := gomdirective.Validate(ins[impl[k]].Src, ins[impl[k]].Path, false, f)
			udiags = diag.DemoteAllowed(udiags, allows)
			results[impl[k]].Diagnostics = append(results[impl[k]].Diagnostics, udiags...)
		}
	}

	ress, diags := resolve.Files(files, resolveConfig(&o))
	for i, res := range ress {
		results[impl[i]].Resolved = res
	}
	diags = diag.DemoteAllowed(diags, allows)
	spread(results[impl[0]], byPath, diags)
	upstreamFailed := diags.HasError()

	tfs, diags := check.Files(ress, o.Sigs)
	for i, tf := range tfs {
		results[impl[i]].Typed = tf
	}
	diags = diag.DemoteAllowed(diags, allows)
	spread(results[impl[0]], byPath, diags)
	upstreamFailed = upstreamFailed || diags.HasError()

	// The unit's declaration universe, for the per-file envs below:
	// every file's typed declarations, plus the requalified type
	// declarations the signature source loaded (imported ADTs).
	var unitDecls []check.Decl
	for _, tf := range tfs {
		unitDecls = append(unitDecls, tf.Decls...)
	}
	if ts, ok := o.Sigs.(check.TypeDeclSource); ok {
		for _, td := range ts.TypeDecls() {
			unitDecls = append(unitDecls, td)
		}
	}

	// The unit's per-file phases run independently, but the package
	// is still atomic on failure: a pattern or lowering error in any
	// member withholds every output — a partial package would emit
	// files that reference declarations which never materialized.
	unitFailed := false
	seenEmit := map[emitDiagKey]bool{}
	cores := make([]*core.File, 0, len(impl))
	type unitMember struct {
		i     int
		in    Input
		r     *Result
		coref *core.File
	}
	var members []unitMember
	for k, i := range impl {
		in := ins[i]
		r := results[i]
		tf := tfs[k]

		var siblings []check.Decl
		for _, d := range unitDecls {
			if d.Span().File == in.Path {
				continue // the file's own declarations index from f.Decls
			}
			siblings = append(siblings, d)
		}

		po := pattern.Options{Resolver: diag.NewMapResolver(map[string][]byte{in.Path: in.Src})}
		if o.Pattern != nil {
			if o.Pattern.Resolver != nil {
				po.Resolver = o.Pattern.Resolver
			}
			po.MaxCounterexamples = o.Pattern.MaxCounterexamples
			po.Decls = append(po.Decls, o.Pattern.Decls...)
		}
		po.Decls = append(po.Decls, siblings...)
		pdiags := pattern.CheckFile(tf, po)
		pdiags = diag.DemoteAllowed(pdiags, allows)
		r.Diagnostics = append(r.Diagnostics, pdiags...)
		if diag.List(pdiags).HasError() || o.CheckOnly || upstreamFailed {
			unitFailed = unitFailed || diag.List(pdiags).HasError() || upstreamFailed
			continue
		}
		testsMode := o.Lower != nil && o.Lower.Tests
		if tf.TestOnly && !testsMode {
			// Checked with the unit, but no production output exists
			// for a `_test.gom` member under gom build.
			continue
		}

		le := lower.Env{Lines: diag.NewLineIndex(in.Src), Siblings: siblings}
		if o.Lower != nil {
			le = *o.Lower
			le.Lines = diag.NewLineIndex(in.Src)
			le.Siblings = siblings
		}
		applyInterfaceSurface(&le, &o, filepath.Dir(in.Path), tf.Package)
		coref, ldiags := lower.File(tf, &le)
		coref.SelfImportPath = o.SelfImportPath
		ldiags = diag.DemoteAllowed(ldiags, allows)
		r.Core = coref
		cores = append(cores, coref)
		r.Diagnostics = append(r.Diagnostics, ldiags...)
		if diag.List(ldiags).HasError() {
			unitFailed = true
			continue
		}
		members = append(members, unitMember{i: i, in: in, r: r, coref: coref})
	}
	// Package initialization is a property of the unit, not of one
	// file: the residual-cycle check builds its dependency graph
	// over every member's lowered Core declarations, so a cycle
	// routed through sibling `let`s is reported here rather than
	// left for `go build` to name generated temporaries. The same
	// unit scope applies to @tailrec's R4 — a mutual-recursion
	// cycle routed through sibling declarations is reported here
	// as E0904 rather than escaping the proof obligation.
	if len(cores) > 0 {
		udiags := lower.CheckInitCycles(cores)
		spread(results[impl[0]], byPath, udiags)
		unitFailed = unitFailed || diag.List(udiags).HasError()
		udiags = lower.CheckTailRecMutual(cores)
		spread(results[impl[0]], byPath, udiags)
		unitFailed = unitFailed || diag.List(udiags).HasError()
	}
	// Constructor metadata for concrete generic ADT instantiations is
	// package-unit metadata. Scan after every member reached Core so two
	// files using the same instantiation share one registration; the
	// first production member emits it for the package.
	overlay := codegen.ScanUnitADTOverlay(cores)
	owner := -1
	for idx, m := range members {
		if !m.coref.TestOnlyFile {
			owner = idx
			break
		}
	}
	for idx, m := range members {
		out, err := codegen.FileWithUnitADTOverlay(m.coref, m.in.Src, overlay, idx == owner)
		if err != nil {
			return nil, err
		}
		retargetOutputLines(out, m.in.Path, m.in.LinePath)
		// Emit diagnostics are unit-level: every member file's codegen
		// claims the same package-scope names, so a sibling decl's
		// eviction is reported identically by each member — keep
		// only the first copy of each (code, span, message).
		for _, d := range diag.DemoteAllowed(out.Diags, allows) {
			k := emitDiagKey{code: d.Code, span: d.Span, msg: d.Message}
			if seenEmit[k] {
				continue
			}
			seenEmit[k] = true
			m.r.Diagnostics = append(m.r.Diagnostics, d)
		}
		// An emit error (E0608's verbatim double-claim) means the
		// generated package cannot compile — withhold every member
		// output like any other unit-level failure. The name listing
		// survives on EmitNames either way: `gom dump -phase=emit`
		// still reports the names behind a withheld collision.
		unitFailed = unitFailed || diag.List(out.Diags).HasError()
		m.r.EmitNames = out.EmitNames
		m.r.Output = out
	}
	if unitFailed {
		for _, i := range impl {
			results[i].Output = nil
		}
	}
	return results, nil
}

// emitDiagKey deduplicates emit-ledger warnings across a package's
// member files — the unit-wide name allocation makes every member
// produce the same (code, span, message) for a sibling decl.
type emitDiagKey struct {
	code diag.Code
	span diag.Span
	msg  string
}

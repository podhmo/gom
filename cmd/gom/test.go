package main

// This file holds the `gom test` command body (docs/design.md
// section 4.8): compile the inputs in test mode (lower.Env.Tests),
// write the generated .go and _test.go files next to their .gom
// sources, run `go test -json` per package directory, and translate
// the events into the spec section 12 message stream — "test"
// objects per test plus "diagnostic" objects for toolchain errors.

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/codegen"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/syntax"
)

// runTest implements `gom test [-format F] [-q|--quiet] [FILE|DIR ...]
// [-- GO-TEST-FLAGS]` — arguments after "--" pass verbatim to the
// `go test` invocation of each input directory (spec section 12;
// docs/decisions/2026-11-05-gom-test-go-test-flags.md).
func runTest(args []string, stdout, stderr io.Writer) int {
	// The split must happen before flag parsing: the FlagSet would
	// swallow "--" itself and hand go test's flags to expandInputs
	// as source paths.
	gomArgs, goArgs := args, []string(nil)
	if i := slices.Index(args, "--"); i >= 0 {
		gomArgs, goArgs = args[:i], args[i+1:]
	}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of test:

	gom test [flags] [FILE|DIR ...] [-- GO-TEST-FLAGS]
	    compile and run tests in the input packages; no arguments means the
	    current directory. Arguments after -- pass verbatim to go test.

Flags:`)
		fs.PrintDefaults()
	}
	format := reportFormatFlag(fs)
	quiet := fs.Bool("q", false, "suppress the raw Go stack trace in panic output")
	fs.BoolVar(quiet, "quiet", false, "suppress the raw Go stack trace in panic output")
	update := fs.Bool("update", false, "update snapshot files")
	fs.BoolVar(update, "u", false, "update snapshot files")
	strict := &strictFlag{}
	fs.Var(strict, "strict", "exit non-zero on warnings; -strict=CODES limits to the listed codes")
	if err := fs.Parse(gomArgs); err != nil {
		return flagError(err)
	}
	warnInvalidReportFormatEnv(fs, stderr, fs.Name())
	if err := checkFormat(*format); err != nil {
		fmt.Fprintf(stderr, "gom test: %v\n", err)
		return diag.ExitInternal
	}
	inPaths, err := expandInputs(fs.Args(), false)
	if err != nil {
		fmt.Fprintf(stderr, "gom test: %v\n", err)
		return diag.ExitInternal
	}
	inputs, err := readInputs(inPaths)
	if err != nil {
		fmt.Fprintf(stderr, "gom test: %v\n", err)
		return diag.ExitInternal
	}

	// Tests is non-nil (possibly empty) so the summary reports the
	// "tests" counts even when the run never reaches go test.
	rep := diag.Report{Files: inputNames(inputs), Tests: []diag.TestResult{}}
	srcs := map[string][]byte{}
	for _, in := range inputs {
		noteInputSource(srcs, in)
	}
	// The .gom files of one directory compile as one package unit,
	// like gom build — a test file sees its siblings' declarations,
	// and a member's failure withholds the whole package's outputs.
	results, gomi, err := compileInputs(inputs, false, nil, "", func(o *build.Options) {
		o.Lower.Tests = true
	})
	if err != nil {
		fmt.Fprintf(stderr, "gom test: %v\n", err)
		return diag.ExitInternal
	}
	for _, r := range results {
		rep.Diagnostics = append(rep.Diagnostics, r.Diagnostics...)
	}
	// The same package-level interface pass as gom build — `gom
	// test` writes generated code too, so a package whose .gomi
	// contract failed (E0601/E0603, or an unverifiable interface)
	// gets no output and no test run (spec section 7.8;
	// docs/decisions/2026-11-04-gomi-conformance-in-gom-test.md).
	failed := checkInterfaces(inputs, results, &rep, srcs, nil, gomi)

	// Write the generated files of every clean input — `gom test`
	// is a build as well as a run. go test runs only when the whole
	// input set compiled: a partial package would report errors
	// about code that is simply not regenerated.
	var writeErrs []error
	for i, r := range results {
		if r.Output == nil || failed[r] {
			continue
		}
		in := inputs[i]
		dst, err := outputPath(in.path, "", len(inputs))
		if err != nil {
			writeErrs = append(writeErrs, err)
			continue
		}
		if syntax.IsTestOnlyFile(in.path) {
			// A `_test.gom` source owns the natural `_test.go` output
			// name. Every declaration already lives in Output.TestSource;
			// there is no production half to write under gom test. The
			// pre-file-level-test layout emitted `<base>_test_test.go` for
			// the same source; remove that compiler-generated artifact so
			// old and new outputs cannot redeclare the same Test functions.
			legacy := strings.TrimSuffix(dst, ".go") + "_test.go"
			removeStaleGenerated(legacy, &writeErrs)
			switch {
			case r.Output.TestSource != nil:
				if err := writeGenerated(dst, r.Output.TestSource); err != nil {
					writeErrs = append(writeErrs, fmt.Errorf("%s: %w", dst, err))
					continue
				}
				rep.Outputs = append(rep.Outputs, dst)
			default:
				removeStaleGenerated(dst, &writeErrs)
			}
			continue
		}
		if err := writeGenerated(dst, r.Output.Source); err != nil {
			writeErrs = append(writeErrs, fmt.Errorf("%s: %w", dst, err))
			continue
		}
		rep.Outputs = append(rep.Outputs, dst)
		tst := internalTestOutputPath(dst)
		switch {
		case r.Output.TestSource != nil:
			if err := writeGenerated(tst, r.Output.TestSource); err != nil {
				writeErrs = append(writeErrs, fmt.Errorf("%s: %w", tst, err))
				continue
			}
			rep.Outputs = append(rep.Outputs, tst)
		default:
			removeStaleGenerated(tst, &writeErrs)
		}
		// The compiler-owned test half moved from `<base>_test.go` to
		// `<base>__internal_test.go` so a user-written `<base>_test.gom`
		// can own the natural name. Remove only stale gom-generated output
		// of the old layout; a handwritten file stays untouched, and an
		// existing `<base>_test.gom` now owns that path.
		legacy := strings.TrimSuffix(dst, ".go") + "_test.go"
		legacyOwner := strings.TrimSuffix(in.path, ".gom") + "_test.gom"
		if _, err := os.Stat(legacyOwner); os.IsNotExist(err) {
			removeStaleGenerated(legacy, &writeErrs)
		}
	}
	for _, e := range writeErrs {
		rep.Diagnostics = append(rep.Diagnostics,
			outputWriteDiag(e))
	}
	if len(writeErrs) > 0 {
		if err := emitReport(stdout, *format, rep, srcs, gomi); err != nil {
			fmt.Fprintf(stderr, "gom test: %v\n", err)
		}
		return strictExit(rep, strict)
	}

	if !diag.List(rep.Diagnostics).HasError() {
		runGoTests(inputs, results, failed, *quiet, *update, goArgs, &rep)
	}
	if err := emitReport(stdout, *format, rep, srcs, gomi); err != nil {
		fmt.Fprintf(stderr, "gom test: %v\n", err)
		return diag.ExitInternal
	}
	return strictExit(rep, strict)
}

// snapshotUpdateEnv pins the update switch in the go-test child either
// way: an inherited GOM_TEST_UPDATE_SNAPSHOTS=1 must not turn an
// ordinary verification run into a baseline rewrite.
func snapshotUpdateEnv(update bool) []string {
	value := "GOM_TEST_UPDATE_SNAPSHOTS=0"
	if update {
		value = "GOM_TEST_UPDATE_SNAPSHOTS=1"
	}
	return append(os.Environ(), value)
}

// testDir groups the inputs of one package directory for a single
// `go test` invocation.
type testDir struct {
	dir      string                         // absolute path go test runs in
	inputs   []input                        // .gom inputs of this package
	results  []*build.Result                // parallel to inputs — the unit results
	mappings map[string]codegen.TestMapping // generated Go func → `test "name"` decl
	pos      *build.GoPosIndex              // go tool positions → .gom spans
}

// runGoTests runs `go test -json` in each input directory (first-seen
// order) and folds the events into the report: "test" results per
// Go test function and E0001 diagnostics for toolchain failures.
// Results in failed — packages the interface pass withheld — do not
// join a directory's test run, the same withhold gom build applies
// to their .go output.
func runGoTests(inputs []input, results []*build.Result, failed map[*build.Result]bool, quiet bool, update bool, goArgs []string, rep *diag.Report) {
	var dirs []*testDir
	byDir := map[string]*testDir{}
	for i, in := range inputs {
		r := results[i]
		if r.Output == nil || failed[r] {
			continue
		}
		dir, err := filepath.Abs(filepath.Dir(in.path))
		if err != nil {
			dir = filepath.Dir(in.path)
		}
		d := byDir[dir]
		if d == nil {
			d = &testDir{dir: dir, mappings: map[string]codegen.TestMapping{}}
			byDir[dir] = d
			dirs = append(dirs, d)
		}
		d.inputs = append(d.inputs, in)
		d.results = append(d.results, r)
		for _, m := range r.Output.Tests {
			d.mappings[m.Func] = m
		}
	}

	// The go→gom position index of each directory covers exactly the
	// inputs go test sees — build errors in gom-generated code name
	// the .gom file through its //line directives (design.md 2.2).
	// Registering each output's anchor table makes the fold
	// table-aware: a report on a drifted generated line lands on
	// its real construct instead of a wrong-but-real .gom line.
	for _, d := range dirs {
		srcs := make(map[string][]byte, len(d.inputs))
		for _, in := range d.inputs {
			srcs[in.path] = in.src
		}
		d.pos = build.NewGoPosIndex(d.dir, srcs)
		for j, in := range d.inputs {
			out := d.results[j].Output
			if out == nil {
				continue
			}
			d.pos.AddLineAlias(generatedLinePath(in.path), in.path)
			d.pos.AddSourceMap(in.path, out.Source, out.SourceMap)
			if out.TestSourceMap != nil {
				d.pos.AddSourceMap(in.path, out.TestSource, out.TestSourceMap)
			}
		}
	}

	for _, d := range dirs {
		run, err := build.RunGoTestEnv("", d.dir, snapshotUpdateEnv(update), goArgs...)
		if err != nil {
			// go test could not be invoked at all or broke its output
			// contract — the toolchain itself failed, which is a
			// go-tool error like a build failure.
			rep.Diagnostics = append(rep.Diagnostics,
				goToolStartDiag("go test", err))
			continue
		}
		if len(run.Events) == 0 {
			// go test never reached the test binary — a missing
			// go.mod or unusable flags reports on stderr instead of
			// the event stream.
			if !run.Failed && strings.TrimSpace(run.Stderr) == "" {
				continue
			}
			dg := diag.Error("E0001", "go test failed before running tests").
				From(diag.SourceGo).
				Set("tool", "go test")
			if run.Stderr != "" {
				output := d.renderTrace(run.Stderr, quiet)
				dg = dg.Set("output", output).
					AddDetail("go test output", strings.Split(strings.TrimRight(output, "\n"), "\n")...)
			}
			rep.Diagnostics = append(rep.Diagnostics, dg)
			continue
		}
		res := build.FoldGoTest(run.Events)
		if res.BuildFailed {
			rep.Diagnostics = append(rep.Diagnostics, d.buildOutputDiagnostics(res.BuildOutput)...)
		}
		testFailed := false
		for _, o := range res.Tests {
			tr := diag.TestResult{
				Func:    o.Func,
				OK:      o.OK,
				Skipped: o.Skipped,
				Elapsed: o.Elapsed,
				Output:  d.renderTrace(o.Output, quiet),
			}
			if m, ok := d.mappings[o.Func]; ok {
				tr.Name, tr.Span = m.Name, m.NameSp
			} else {
				tr.Name = o.Func
			}
			if !tr.OK {
				testFailed = true
			}
			rep.Tests = append(rep.Tests, tr)
		}
		// A failed run no test explains — a panic in package init or
		// TestMain — reports its package-level output as a toolchain
		// error.
		if run.Failed && !testFailed && !res.BuildFailed {
			out := res.PackageOutput
			if out == "" {
				out = run.Stderr
			}
			dg := diag.Error("E0001", "go test failed without running a test").
				From(diag.SourceGo).
				Set("tool", "go test")
			if out != "" {
				dg = dg.Set("output", d.renderTrace(out, quiet))
			}
			rep.Diagnostics = append(rep.Diagnostics, dg)
		}
	}
}

// buildOutputDiagnostics turns a package's build-output events into
// E0001 diagnostics: each "file:line:col: msg" line maps back to the
// .gom input it names — the generated files' //line directives make
// gom positions appear verbatim in build errors. Lines that name no
// input (errors in hand-written .go files) and non-position lines
// stay positionless, carrying the raw text in data.
func (d *testDir) buildOutputDiagnostics(lines []string) []diag.Diagnostic {
	return build.GoToolDiagnostics(lines, "go test", d.pos)
}

// rawTraceMarker separates the .gom-position re-render of a panic or
// goroutine dump from the verbatim go test output that follows it
// (docs/decisions/2026-11-05-gom-test-panic-stack.md).
const rawTraceMarker = "--- raw go stack trace ---"

// renderTrace gives a panic or goroutine dump the spec section 12
// two-part shape: the .gom-position re-render first, then the raw Go
// trace under a marker line. quiet suppresses the raw half. Output
// with no resolvable .gom frame — ordinary test text, a stack that
// stays entirely in toolchain code — returns unchanged, so a failed
// conversion can never lose the raw trace.
func (d *testDir) renderTrace(out string, quiet bool) string {
	rendered := d.pos.RenderStack(out)
	if rendered == out {
		return out
	}
	if quiet {
		return rendered
	}
	var b strings.Builder
	b.WriteString(rendered)
	if !strings.HasSuffix(rendered, "\n") {
		b.WriteByte('\n')
	}
	b.WriteByte('\n')
	b.WriteString(rawTraceMarker)
	b.WriteByte('\n')
	b.WriteString(out)
	return b.String()
}

// isGomGenerated reports whether path names an existing file that
// starts with gom's generated-code marker — the guard that keeps
// `gom test` from deleting a hand-written _test.go.
func isGomGenerated(path string) bool {
	src, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.HasPrefix(string(src), "// Code generated by gom. DO NOT EDIT.")
}

// internalTestOutputPath is the compiler-owned test-half path of an
// ordinary `.gom` source. The double-underscore `internal` infix keeps
// the path distinct from the natural output of a user-owned
// `<base>_test.gom` source.
func internalTestOutputPath(dst string) string {
	return strings.TrimSuffix(dst, ".go") + "__internal_test.go"
}

// removeStaleGenerated removes path only when it is gom-generated
// output; handwritten files are never touched.
func removeStaleGenerated(path string, writeErrs *[]error) {
	if isGomGenerated(path) {
		if err := os.Remove(path); err != nil {
			*writeErrs = append(*writeErrs, fmt.Errorf("%s: %w", path, err))
		}
	}
}

package main

// This file holds the `gom run` command body (spec section 12,
// docs/decisions/2026-11-18-gom-run.md): compile and write like
// `gom build`, link the single main package to a temp binary, then
// exec it. Built on `go build` rather than `go run` so the child's
// exit code passes through exactly; ordinary output streams untouched,
// while crash output gains source-map positions (decision
// 2026-12-03-runtime-panic-position-display).

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/diag"
)

// runGomRun implements `gom run [-format F] [FILE|DIR ...] [-- ARGS]`.
// Arguments after "--" go to the program; everything before is flags
// and inputs like `gom build` (the same split `gom test` needs —
// flag parsing would swallow "--" and hand program args to
// expandInputs). The inputs must all land in one package directory
// and that package must be `package main`: `go run` has the same
// restriction and this command is its spelling.
//
// The spec-12 message stream appears only when compilation or the
// link step fails — on success stdout/stderr belong to the program
// alone (a trailing summary would corrupt piped program output) and
// the exit code is the program's own.
func runGomRun(args []string, stdout, stderr io.Writer) int {
	return runGomRunWithHooks(args, stdout, stderr, nil)
}

// runChildHooks observes the cache-release boundary in the testable body
// of runGomRun. Production passes nil.
type runChildHooks struct {
	beforeRelease func(*gomiSourceCache)
	beforeStart   func(*gomiSourceCache)
}

// completeRunPackageInputs adds every direct .gom sibling in runDir that
// the user did not already name. `gom run` links the directory as one Go
// package, so compiling only the named files would make the compile unit
// narrower than the link unit. Added members are auto inputs: they compile
// and emit as package members, but they do not make an outputless explicit
// input (such as a test-only file) satisfy the package-main gate.
func completeRunPackageInputs(inputs []input, runDir string) ([]input, error) {
	matches, err := filepath.Glob(filepath.Join(runDir, "*.gom"))
	if err != nil {
		return nil, err
	}
	slices.Sort(matches)
	seen := map[string]bool{}
	for _, in := range inputs {
		seen[inputKey(in.path)] = true
	}
	out := slices.Clone(inputs)
	for _, path := range matches {
		if st, err := os.Stat(path); err != nil || st.IsDir() {
			continue
		}
		clean := filepath.Clean(path)
		if seen[inputKey(clean)] {
			continue
		}
		src, err := os.ReadFile(clean)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", clean, err)
		}
		seen[inputKey(clean)] = true
		out = append(out, input{path: clean, src: src, auto: true})
	}
	return out, nil
}

func runGomRunWithHooks(args []string, stdout, stderr io.Writer, hooks *runChildHooks) int {
	gomArgs, progArgs := args, []string(nil)
	if i := slices.Index(args, "--"); i >= 0 {
		gomArgs, progArgs = args[:i], args[i+1:]
	}
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of run:

	gom run [flags] [FILE|DIR ...] [-- ARGS]
	    build one package main and execute it; no arguments means the current
	    directory. Inputs must belong to a single package directory. A file
	    input names one package member, but direct .gom siblings compile and
	    link as the same package. Arguments after -- pass to the program.

Flags:`)
		fs.PrintDefaults()
	}
	format := reportFormatFlag(fs)
	if err := fs.Parse(gomArgs); err != nil {
		return flagError(err)
	}
	warnInvalidReportFormatEnv(fs, stderr, fs.Name())
	if err := checkFormat(*format); err != nil {
		fmt.Fprintf(stderr, "gom run: %v\n", err)
		return diag.ExitInternal
	}
	inPaths, err := expandInputs(fs.Args(), false)
	if err != nil {
		fmt.Fprintf(stderr, "gom run: %v\n", err)
		return diag.ExitInternal
	}
	inputs, err := readInputs(inPaths)
	if err != nil {
		fmt.Fprintf(stderr, "gom run: %v\n", err)
		return diag.ExitInternal
	}
	// One package directory: `go run` runs one package, and the
	// generated main must live where its module resolves.
	dirs := map[string]bool{}
	for _, in := range inputs {
		dirs[filepath.Dir(filepath.Clean(in.path))] = true
	}
	if len(dirs) != 1 {
		fmt.Fprintf(stderr, "gom run: inputs must belong to a single package directory (got %d)\n", len(dirs))
		return diag.ExitInternal
	}
	runDir := ""
	for d := range dirs {
		runDir = d
	}
	// `gom run` links the package directory, so file inputs cannot be a
	// file-list compile unit. Complete the direct .gom sibling set here;
	// driver-added members stay auto so they do not rescue an explicit
	// input that has no production output in the package-main check below.
	inputs, err = completeRunPackageInputs(inputs, runDir)
	if err != nil {
		fmt.Fprintf(stderr, "gom run: %v\n", err)
		return diag.ExitInternal
	}
	// Outside a module, synthesize the invocation-scoped scratch module
	// before dependency discovery so module-aware imports resolve under
	// gom.local/scratch. It is removed when this command returns.
	_, _, inModule := moduleOf(runDir)
	var restore func()
	if !inModule {
		defer func() {
			if restore != nil {
				restore()
			}
		}()
		// A parent go.work otherwise captures every Go subprocess. The
		// scratch module is deliberately self-contained, so workspace
		// resolution is disabled for this invocation. cmd/gom is a
		// single-command process; tests already pin GOWORK=off for the
		// same isolation.
		restore = setEnv("GOWORK", "off")
	}
	cleanupScratch, err := ensureScratchModule(runDir)
	if err != nil {
		fmt.Fprintf(stderr, "gom run: %v\n", err)
		return diag.ExitInternal
	}
	defer cleanupScratch()

	inputs, err = expandModuleLocalDeps(inputs)
	if err != nil {
		fmt.Fprintf(stderr, "gom run: %v\n", err)
		return diag.ExitInternal
	}

	rep := diag.Report{Files: inputNames(inputs)}
	srcs := map[string][]byte{}
	for _, in := range inputs {
		noteInputSource(srcs, in)
	}
	// No incremental cache: the link step needs the compiled output
	// and a hit supplies none, matching runBuild's -go/-vet opt-out.
	results, gomi, err := compileInputs(inputs, false, nil, "", nil)
	if err != nil {
		fmt.Fprintf(stderr, "gom run: %v\n", err)
		return diag.ExitInternal
	}
	for _, r := range results {
		rep.Diagnostics = append(rep.Diagnostics, r.Diagnostics...)
	}
	failed := checkInterfaces(inputs, results, &rep, srcs, nil, gomi)

	// Write generated code beside the sources — the same contract
	// `gom build` and `gom test` have, so the package stays the
	// module-resolvable unit the go tool runs.
	var writeErrs []error
	mainDst := runDir
	hasMain := false
	for i, r := range results {
		if r == nil || r.Output == nil || failed[r] {
			continue
		}
		d, err := outputPath(inputs[i].path, "", len(inputs))
		if err != nil {
			writeErrs = append(writeErrs, err)
			continue
		}
		if err := writeGenerated(d, r.Output.Source); err != nil {
			writeErrs = append(writeErrs, fmt.Errorf("%s: %w", d, err))
			continue
		}
		rep.Outputs = append(rep.Outputs, d)
		if !inputs[i].auto {
			mainDst = d
			if isMainSource(r.Output.Source) {
				hasMain = true
			}
		}
	}
	for _, e := range writeErrs {
		rep.Diagnostics = append(rep.Diagnostics,
			outputWriteDiag(e))
	}
	if len(writeErrs) > 0 {
		if err := emitReport(stdout, *format, rep, srcs, gomi); err != nil {
			fmt.Fprintf(stderr, "gom run: %v\n", err)
		}
		return rep.ExitCode()
	}
	if rep.ExitCode() != 0 {
		if err := emitReport(stdout, *format, rep, srcs, gomi); err != nil {
			fmt.Fprintf(stderr, "gom run: %v\n", err)
		}
		return rep.ExitCode()
	}
	if !hasMain {
		fmt.Fprintf(stderr, "gom run: %s is not a package main (no generated file declares `package main`)\n", mainDst)
		return diag.ExitInternal
	}

	// The position table folds `go build` diagnostics onto .gom
	// spans exactly like runGoTools.
	abs, err := filepath.Abs(runDir)
	if err != nil {
		abs = runDir
	}
	posSrcs := make(map[string][]byte, len(inputs))
	for _, in := range inputs {
		posSrcs[in.path] = in.src
	}
	pos := build.NewGoPosIndex(abs, posSrcs)
	for i, r := range results {
		if r == nil || r.Output == nil {
			continue
		}
		pos.AddLineAlias(generatedLinePath(inputs[i].path), inputs[i].path)
		pos.AddSourceMap(inputs[i].path, r.Output.Source, r.Output.SourceMap)
	}
	bin, run, err := build.RunGoRunBin("", abs)
	if err != nil {
		rep.Diagnostics = append(rep.Diagnostics,
			goToolStartDiag("go build", err))
		if err := emitReport(stdout, *format, rep, srcs, gomi); err != nil {
			fmt.Fprintf(stderr, "gom run: %v\n", err)
		}
		return diag.ExitInternal
	}
	defer os.RemoveAll(filepath.Dir(bin))
	if run.Failed {
		rep.Diagnostics = append(rep.Diagnostics,
			build.GoToolDiagnostics(run.Lines(), "go build", pos)...)
		if err := emitReport(stdout, *format, rep, srcs, gomi); err != nil {
			fmt.Fprintf(stderr, "gom run: %v\n", err)
		}
		return rep.ExitCode()
	}

	// Compilation and every diagnostic-rendering fallback are finished at
	// this point. Release the exact dependency bytes before the child can
	// keep this process alive; the cache is invocation-scoped, so later
	// commands still reread what they need.
	if hooks != nil && hooks.beforeRelease != nil {
		hooks.beforeRelease(gomi)
	}
	gomi.clear()
	if hooks != nil && hooks.beforeStart != nil {
		hooks.beforeStart(gomi)
	}

	// Workspace isolation ends with compilation. The executed program is
	// user code and must inherit the caller's normal Go environment.
	if restore != nil {
		restore()
		restore = nil
	}
	// The program inherits the caller's working directory — the same
	// place `go run ./pkg` would run it — and its stdio and exit
	// code pass through. Panic stderr is the one exception: it is
	// re-rendered with source-map columns after the child exits (normal
	// stderr still streams unchanged).
	cmd := exec.Command(bin, progArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = stdout
	panicErr := newPanicTraceWriter(stderr, pos.RenderStackInPlace)
	cmd.Stderr = panicErr
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "gom run: cannot run %s: %v\n", bin, err)
		return diag.ExitInternal
	}
	defer panicErr.finish()
	// Forward process signals to the child like `go run` does —
	// without this a Ctrl-C kills `gom run` but leaves the program
	// running detached. Registering the signals also stops the
	// default action here: the parent survives the signal and
	// reports the child's own status (a signal death surfaces as
	// 128+signal below).
	sigc := make(chan os.Signal, 8)
	signal.Notify(sigc, syscall.SIGINT, syscall.SIGTERM,
		syscall.SIGHUP, syscall.SIGQUIT)
	relay := make(chan struct{})
	go func() {
		for {
			select {
			case s := <-sigc:
				_ = cmd.Process.Signal(s)
			case <-relay:
				return
			}
		}
	}()
	err = cmd.Wait()
	close(relay)
	signal.Stop(sigc)
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			if code := ee.ExitCode(); code >= 0 {
				return code
			}
			// A signal-killed child has no exit code: ExitCode()
			// is -1, which os.Exit would truncate to 255. Report
			// the shell-conventional 128+signal instead.
			if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				return 128 + int(ws.Signal())
			}
			return diag.ExitInternal
		}
		fmt.Fprintf(stderr, "gom run: cannot run %s: %v\n", bin, err)
		return diag.ExitInternal
	}
	return 0
}

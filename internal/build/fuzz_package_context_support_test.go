package build_test

// Immutable package-context fuzz target support. The input shape is
// one leading mode byte followed by the mutable caller source:
//
//   0: sibling same-package context through CompileFiles
//   1: fixed dependency import through a prepared .gomi/generated Go package
//   2: fixed @extern declaration plus handwritten Go backing
//
// Only the caller mutates. Context fixtures are prepared once per
// harness process, which keeps file framing, dependency implementation,
// and extern backing outside the mutation oracle.

import (
	"fmt"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/fuzzutil"
	"github.com/podhmo/gom/internal/goimport"
	"github.com/podhmo/gom/internal/gomimport"
	"github.com/podhmo/gom/internal/iface"
	"github.com/podhmo/gom/internal/lower"
	"github.com/podhmo/gom/internal/resolve"
	gomstd "github.com/podhmo/gom/internal/stdlib"
)

const packageContextDependencyPath = "example.com/fuzzctx/dep"

var packageContextSibling = []byte(`package m

type Box = { value: Int }

let base = 40

fn bump (x: Int) -> Int = x + 1

fn box (x: Int) -> Box = { value = x }
`)

var packageContextExtern = []byte(`package m

@extern
fn extern_bump (x: Int) -> Int
`)

var packageContextBacking = []byte(`package m

// externBump backs the immutable extern declaration in context.gom.
func externBump(x int64) int64 { return x + 1 }
`)

type packageContextHarness struct {
	plainOpts *build.Options
	plainImp  types.Importer
	depOpts   *build.Options
	depImp    types.Importer
}

func packageContextSeed(mode byte) []byte {
	switch mode % 3 {
	case 0:
		return []byte(`package m

fn use () -> Int = bump base
fn use_box () -> Int = {
  let b = box 1
  b.value
}
`)
	case 1:
		return []byte("package m\n\nimport \"" + packageContextDependencyPath + "\"\n\nfn use () -> Int = dep.bump (dep.answer ())\n")
	default:
		return []byte(`package m

fn use () -> Int = extern_bump 41
`)
	}
}

func packageContextOutOfScope(input []byte) bool {
	return len(input) > 1 && strings.Contains(string(input[1:]), "@extern")
}

func newPackageContextHarness(t testing.TB) *packageContextHarness {
	t.Helper()
	plainOpts, plainImp := compileOracles(t)
	depOpts, depImp := preparePackageContextDependency(t)
	return &packageContextHarness{
		plainOpts: plainOpts,
		plainImp:  plainImp,
		depOpts:   depOpts,
		depImp:    depImp,
	}
}

func preparePackageContextDependency(t testing.TB) (*build.Options, types.Importer) {
	t.Helper()
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Logf("no `go` binary on PATH: dependency context mode degrades to rejection")
		return nil, nil
	}
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	depDir := filepath.Join(root, "dep")
	if err := os.MkdirAll(depDir, 0o755); err != nil {
		t.Fatal(err)
	}
	gomod := fmt.Sprintf("module example.com/fuzzctx\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => %s\n", repoRoot)
	files := map[string]string{
		filepath.Join(root, "go.mod"): gomod,
		filepath.Join(depDir, "dep.gom"): `package dep

fn answer () -> Int = 41
fn bump (x: Int) -> Int = x + 1
`,
		filepath.Join(depDir, "dep.gomi"): `package dep

fn answer () -> Int
fn bump (x: Int) -> Int
`,
	}
	for path, body := range files {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	exported := map[string]bool{"answer": true, "bump": true}
	r, err := build.Compile(build.Input{Path: "dep/dep.gom", Src: []byte(files[filepath.Join(depDir, "dep.gom")])}, &build.Options{
		Exports: func(dir, pkg string) map[string]bool { return exported },
	})
	if err != nil {
		t.Fatalf("compile immutable dependency: %v", err)
	}
	if r.Diagnostics.HasError() || r.Output == nil {
		t.Fatalf("immutable dependency fixture does not compile: %v", r.Diagnostics)
	}
	if err := os.WriteFile(filepath.Join(depDir, "dep.go"), r.Output.Source, 0o644); err != nil {
		t.Fatal(err)
	}

	gl := goimport.New(&goimport.Config{Dir: root, GoBin: gobin})
	mods := map[string]map[string]*resolve.Symbol{}
	ml := gomimport.New(&gomimport.Config{Dir: root, Go: allowLoader{gl}, Sigs: gl, Modules: mods})
	opts := gomstd.Apply(&build.Options{
		Loader:        ml,
		Sigs:          ml,
		Modules:       mods,
		Lower:         &lower.Env{GoSig: gl.GoSigOf, Types: ml, FuncArity: ml.ArityOf, FuncType: ml.FuncTypeOf, FuncNOfNamed: ml.FuncNOfNamed, CollectionOfNamed: ml.CollectionOfNamed, GoUnderlyingSliceOrArrayPtr: gl.GoUnderlyingIsSliceOrArrayPtr, GoUnderlyingKind: gl.GoUnderlyingKind},
		Exports:       iface.ExportNames,
		AbstractTypes: iface.AbstractNames,
	})
	return opts, newExportImporter(gobin, root)
}

func (h *packageContextHarness) check(input []byte) (failures []string, produced bool) {
	if len(input) < 2 {
		return nil, false
	}
	mode := input[0] % 3
	caller := input[1:]
	var ins []build.Input
	opts := h.plainOpts
	imp := h.plainImp
	var extra map[string][]byte
	switch mode {
	case 0:
		ins = []build.Input{
			{Path: "pkg/context.gom", Src: packageContextSibling},
			{Path: "pkg/fuzz.gom", Src: caller},
		}
	case 1:
		ins = []build.Input{{Path: "pkg/fuzz.gom", Src: caller}}
		opts = h.depOpts
		imp = h.depImp
		if opts == nil {
			opts = h.plainOpts
			imp = h.plainImp
		}
	case 2:
		ins = []build.Input{
			{Path: "pkg/context.gom", Src: packageContextExtern},
			{Path: "pkg/fuzz.gom", Src: caller},
		}
		extra = map[string][]byte{"backing.go": packageContextBacking}
	}

	var rs []*build.Result
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				failures = append(failures, fmt.Sprintf("build.CompileFiles panicked\npanic: %v\n%s", rec, debug.Stack()))
			}
		}()
		var err error
		rs, err = build.CompileFiles(ins, opts)
		if err != nil {
			failures = append(failures, fmt.Sprintf("build.CompileFiles returned internal error: %v", err))
		}
	}()
	if len(failures) != 0 {
		return failures, false
	}

	inputLen := map[string]int{}
	for _, in := range ins {
		inputLen[in.Path] = len(in.Src)
	}
	hasError := false
	for ri, r := range rs {
		for i, d := range r.Diagnostics {
			if err := d.Validate(); err != nil {
				failures = append(failures, fmt.Sprintf("result %d diagnostic %d fails validation: %v\ndiag: %+v", ri, i, err, d))
				continue
			}
			if !d.Span.IsZero() {
				if n, ok := inputLen[d.Span.File]; ok && d.Span.End > n {
					failures = append(failures, fmt.Sprintf("result %d diagnostic %d has out-of-bounds span %v (input length %d)\ndiag: %s", ri, i, d.Span, n, d.Message))
				}
			}
			if d.Code == "E0901" {
				failures = append(failures, fmt.Sprintf("result %d diagnostic %d carries internal code E0901: %s\ndiag: %+v", ri, i, d.Message, d))
			}
			if d.Severity.String() == "error" {
				hasError = true
			}
		}
	}

	files := map[string][]byte{}
	for i, r := range rs {
		if r.Output == nil {
			continue
		}
		base := strings.TrimSuffix(filepath.Base(ins[i].Path), ".gom")
		files[base+".go"] = r.Output.Source
		if len(r.Output.TestSource) != 0 {
			files[base+"_test.go"] = r.Output.TestSource
		}
	}
	if hasError {
		if len(files) != 0 {
			failures = append(failures, "output produced alongside error diagnostics")
		}
		return failures, false
	}
	if len(files) != len(ins) {
		// A successful package unit must keep the all-or-nothing output
		// boundary. Interface inputs never occur in this harness.
		failures = append(failures, fmt.Sprintf("successful compile produced %d Go files for %d inputs", len(files), len(ins)))
		return failures, false
	}
	return append(failures, checkGeneratedFiles(files, extra, imp, caller)...), true
}

// knownPackageContextBugs starts empty; keep it separate from the
// single-file compile registry so failure signatures do not conflate the
// two oracle boundaries.
const knownPackageContextBugsCap = 8

var knownPackageContextBugs = map[[32]byte]fuzzutil.KnownBug{}

func packageContextInput(mode byte) []byte {
	out := []byte{mode}
	return append(out, packageContextSeed(mode)...)
}

// FuzzCompilePackageContext mutates only the caller file while sibling,
// dependency, and extern context fixtures stay immutable. The oracle is
// the same canary contract as FuzzCompile: no panic/internal error/hang,
// and successful generated Go must parse/typecheck/vet against the fixed
// package context.
func FuzzCompilePackageContext(f *testing.F) {
	if testing.Short() {
		f.Skip("long test: package-context compile fuzz, skipping in short mode")
	}
	if len(knownPackageContextBugs) > knownPackageContextBugsCap {
		f.Fatalf("knownBugs has %d entries, cap is %d", len(knownPackageContextBugs), knownPackageContextBugsCap)
	}
	h := newPackageContextHarness(f)
	for mode := byte(0); mode < 3; mode++ {
		seed := packageContextInput(mode)
		if failures, produced := h.check(seed); len(failures) != 0 || !produced {
			f.Fatalf("mode %d seed violates the oracle (produced %v): %v", mode, produced, failures)
		}
		f.Add(seed)
	}
	sb := fuzzutil.NewSandbox("TestFuzzCompilePackageContextSandbox", sandboxTimeout, 3<<20)
	defer sb.Close()
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) == 0 || packageContextOutOfScope(input) {
			t.Log("input outside the package-context compile oracle — skipped")
			return
		}
		if bug, ok := fuzzutil.SkipInput(input, knownPackageContextBugs); ok {
			t.Logf("input pinned as unsafe-to-run known bug %q — skipped", bug.Desc)
			return
		}
		fuzzutil.Report(t, input, sb.Run(t, input), knownPackageContextBugs)
	})
}

// TestFuzzCompilePackageContextSandbox is the child side of the
// package-context sandbox. The immutable dependency fixture is prepared
// once here before serving inputs.
func TestFuzzCompilePackageContextSandbox(t *testing.T) {
	if os.Getenv(fuzzutil.EnvSandbox) != "1" {
		t.Skip("sandbox helper — spawned by FuzzCompilePackageContext")
	}
	h := newPackageContextHarness(t)
	fuzzutil.ServeSandbox(t, func(input []byte) {
		fuzzutil.SandboxPhase("compile-package-context")
		failures, _ := h.check(input)
		for _, s := range failures {
			fuzzutil.SandboxFail(s)
		}
	})
}

func TestKnownBugsCompilePackageContext(t *testing.T) {
	fuzzutil.CheckRegistry(t, knownPackageContextBugs, knownPackageContextBugsCap, "../../TODO.md")
}

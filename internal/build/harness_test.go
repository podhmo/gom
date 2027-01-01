package build_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	gotypes "go/types"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/goimport"
	"github.com/podhmo/gom/internal/gomimport"
	"github.com/podhmo/gom/internal/gomtest"
	"github.com/podhmo/gom/internal/iface"
	"github.com/podhmo/gom/internal/lower"
	"github.com/podhmo/gom/internal/resolve"
	gomstd "github.com/podhmo/gom/internal/stdlib"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
	// Keep the named-interface golden helper in the Go test dependency graph.
	_ "github.com/podhmo/gom/testdata/goiface"
	// Generated programs import these outside the test process. Keep
	// their sources in the outer Go test result-cache dependency graph.
	_ "github.com/podhmo/gom/rt"
	_ "github.com/podhmo/gom/stdlib/list"
	_ "github.com/podhmo/gom/stdlib/option"
	_ "github.com/podhmo/gom/stdlib/result"
)

// floatWidthOracle answers the evaluator's width questions from a
// throwaway loader: a named Go type whose underlying is float32
// (testdata's SmallRatio shape) computes at width 32; everything
// else falls back to the default 64. One loader per evaluator —
// the loader's caches are plain maps and the diff harness races
// modes on separate goroutines.
// intWidthOracle answers the evaluator's integer width/signedness
// questions from a throwaway loader. Machine-width int/uint/uintptr
// judge at 64 bits under the implementation's documented Go.Int
// convention; unknown and non-integer underlyings fall back to the
// evaluator default.
func intWidthOracle() func(types.Type) (int, bool, bool) {
	gl := goimport.New(&goimport.Config{Dir: "../.."})
	return func(t types.Type) (int, bool, bool) {
		if g, ok := types.Chase(t).(*types.Go); ok {
			_, _ = gl.Load(g.Ref.Path, true)
		}
		k, ok := gl.GoUnderlyingKind(t)
		if !ok {
			return 0, false, false
		}
		switch k {
		case gotypes.Int, gotypes.Int64:
			return 64, false, true
		case gotypes.Int8:
			return 8, false, true
		case gotypes.Int16:
			return 16, false, true
		case gotypes.Int32:
			return 32, false, true
		case gotypes.Uint, gotypes.Uint64, gotypes.Uintptr:
			return 64, true, true
		case gotypes.Uint8:
			return 8, true, true
		case gotypes.Uint16:
			return 16, true, true
		case gotypes.Uint32:
			return 32, true, true
		}
		return 0, false, false
	}
}

func floatWidthOracle() func(types.Type) (int, bool) {
	gl := goimport.New(&goimport.Config{Dir: "../.."})
	return func(t types.Type) (int, bool) {
		// The underlying lookup consults the loader's interned
		// named-type table — cold for a type no Load interned yet,
		// so warm the ref's own package first (cached after the
		// first query).
		if g, ok := types.Chase(t).(*types.Go); ok {
			_, _ = gl.Load(g.Ref.Path, true)
		}
		k, ok := gl.GoUnderlyingKind(t)
		if !ok {
			return 0, false
		}
		switch k {
		case gotypes.Float32:
			return 32, true
		case gotypes.Float64:
			return 64, true
		}
		return 0, false
	}
}

// These tests run the file-based suites under testdata/ end to end
// through the real driver. suiteOptions is shared by both suites.
//
// `import go` resolves through a real internal/goimport Loader —
// the same object fills the resolve loader, the signature oracle
// and lowering's GoSig hook, mirroring cmd/gom's wiring. Its
// `go list -export` runs in the repository root so imported packages
// resolve in this module's context.
func suiteOptions() *build.Options {
	return suiteOptionsWith(goimport.New(&goimport.Config{Dir: "../.."}))
}

// suiteOptionsWith wires the given loader the same way as
// suiteOptions. A prewarmed loader shared across cases removes the
// per-compile `go list -export` subprocess (~45ms each) that
// dominates the in-process compile phase; sharing is only safe when
// every `import go` path the sources can touch has been loaded
// beforehand (or all use is serial), because the loader's caches are
// plain maps.
func suiteOptionsWith(gl *goimport.Loader) *build.Options {
	// Wire the Gom import oracle the same way cmd/gom does. Golden
	// fixtures covering stdlib short names need the same module table
	// and type/signature adapter as spec fixtures; Go-only behavior
	// still delegates to gl.
	mods := map[string]map[string]*resolve.Symbol{}
	ml := gomimport.New(&gomimport.Config{Dir: "../..", Go: gl, Sigs: gl, Modules: mods})
	return gomstd.Apply(&build.Options{
		Loader:            ml,
		Sigs:              ml,
		Modules:           mods,
		ImportableModules: gomimport.StdlibModulePaths(),
		Lower:             &lower.Env{GoSig: gl.GoSigOf, Types: ml, FuncArity: ml.ArityOf, FuncNOfNamed: ml.FuncNOfNamed, CollectionOfNamed: ml.CollectionOfNamed, GoUnderlyingSliceOrArrayPtr: gl.GoUnderlyingIsSliceOrArrayPtr, GoUnderlyingKind: gl.GoUnderlyingKind},
		Exports:           iface.ExportNames,
		AbstractTypes:     iface.AbstractNames,
	})
}

// sharedSuiteLoader returns a loader already warmed with every
// `import go` path appearing in the given sources, so subsequent
// compiles never spawn `go list -export`. Serial use only — the
// caches are plain maps.
func sharedSuiteLoader(t *testing.T, srcs ...string) *goimport.Loader {
	t.Helper()
	gl := goimport.New(&goimport.Config{Dir: "../.."})
	seen := map[string]bool{}
	for _, src := range srcs {
		for _, m := range goImportRe.FindAllStringSubmatch(src, -1) {
			path := m[1]
			if !seen[path] {
				seen[path] = true
				if _, err := gl.Load(path, true); err != nil {
					t.Fatalf("prewarm go import %q: %v", path, err)
				}
			}
		}
	}
	return gl
}

// fixtureInterfaceSurface rewrites the interface-file callbacks for
// one fixture compilation. Case inputs use suite-relative paths, while
// iface.ExportNames reads from the filesystem: joining the callback's
// relative directory onto the case's suite directory makes a directory
// case's physical .gomi visible without changing build.Options' API.
func fixtureInterfaceSurface(opts *build.Options, fs []gomtest.File) *build.Options {
	if len(fs) == 0 {
		return opts
	}
	out := *opts
	root := fs[0].Dir
	join := func(dir string) string {
		if filepath.IsAbs(dir) {
			return dir
		}
		return filepath.Join(root, filepath.FromSlash(dir))
	}
	if opts.Exports != nil {
		base := opts.Exports
		out.Exports = func(dir, pkg string) map[string]bool {
			return base(join(dir), pkg)
		}
	}
	if opts.AbstractTypes != nil {
		base := opts.AbstractTypes
		out.AbstractTypes = func(dir, pkg string) map[string]bool {
			return base(join(dir), pkg)
		}
	}
	return &out
}

// specCompile drives the full pipeline — the superset of what
// `gom check` reports — and returns the collected diagnostics. A
// case's files compile as one package unit (build.CompileFiles), so
// directory cases exercise the same shared scope and unit checks the
// CLI gives a real package; a single-file case degenerates to
// build.Compile. The loader is taken (not created) so a whole suite
// can share one Go-import session: suites are serial, and after the
// first `import go` lookup the per-package cache removes every
// further `go list -export` subprocess.
func specCompile(gl *goimport.Loader) func([]gomtest.File) ([]diag.Diagnostic, error) {
	// Wire the Gom import oracle the same way cmd/gom does, so spec
	// fixtures can exercise plain `import` rules (stdlib short
	// names, sibling and external-module .gomi resolution) — a
	// bare goimport.Loader rejects every Gom import with E0203.
	mods := map[string]map[string]*resolve.Symbol{}
	ml := gomimport.New(&gomimport.Config{Dir: "../..", Go: gl, Sigs: gl, Modules: mods})
	opts := gomstd.Apply(&build.Options{
		Loader:            ml,
		Sigs:              ml,
		Modules:           mods,
		ImportableModules: gomimport.StdlibModulePaths(),
		Lower:             &lower.Env{GoSig: gl.GoSigOf, Types: ml, FuncArity: ml.ArityOf, FuncNOfNamed: ml.FuncNOfNamed, CollectionOfNamed: ml.CollectionOfNamed, GoUnderlyingSliceOrArrayPtr: gl.GoUnderlyingIsSliceOrArrayPtr, GoUnderlyingKind: gl.GoUnderlyingKind},
		Exports:           iface.ExportNames,
		AbstractTypes:     iface.AbstractNames,
	})
	return func(fs []gomtest.File) ([]diag.Diagnostic, error) {
		ins := make([]build.Input, len(fs))
		for i, f := range fs {
			ins[i] = build.Input{Path: f.Path, Src: f.Src}
		}
		rs, err := build.CompileFiles(ins, fixtureInterfaceSurface(opts, fs))
		if err != nil {
			return nil, err
		}
		var out []diag.Diagnostic
		for _, r := range rs {
			out = append(out, r.Diagnostics...)
		}
		return sanitizeSpecDataPaths(out), nil
	}
}

// sanitizeSpecDataPaths makes loader-context strings portable in spec
// fixtures. Production diagnostics may legitimately name the importing
// module root or package directory; the suite compiles against this
// repository itself, so the checkout prefix would otherwise leak into
// expected JSON.
func sanitizeSpecDataPaths(ds []diag.Diagnostic) []diag.Diagnostic {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		return ds
	}
	for i := range ds {
		if ds[i].Data != nil {
			ds[i].Data = sanitizeSpecDataValue(ds[i].Data, root).(map[string]any)
		}
	}
	return ds
}

func sanitizeSpecDataValue(v any, root string) any {
	switch x := v.(type) {
	case string:
		return strings.ReplaceAll(x, root, "<repo>")
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, v := range x {
			out[k] = sanitizeSpecDataValue(v, root)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, v := range x {
			out[i] = sanitizeSpecDataValue(v, root)
		}
		return out
	default:
		return v
	}
}

// goldenGenerate drives the pipeline to codegen and returns the
// generated files — one per .gom member for a directory case, named
// as `gom build`/`gom test` would write them (the _test.go half
// appears under the manifest's "tests" option; interface members
// yield none). Same shared-loader and unit rationale as specCompile:
// the case's members compile together through build.CompileFiles.
func goldenGenerate(gl *goimport.Loader) func([]gomtest.File, gomtest.CaseOptions) ([]gomtest.GeneratedFile, error) {
	return func(fs []gomtest.File, opts gomtest.CaseOptions) ([]gomtest.GeneratedFile, error) {
		ins := make([]build.Input, len(fs))
		for i, f := range fs {
			ins[i] = build.Input{Path: f.Path, Src: f.Src}
		}
		o := suiteOptionsWith(gl)
		// The manifest's "tests" key selects `gom test` mode: test
		// decls stay in the pipeline so members emit their _test.go
		// half (the sibling test-name tagging surface).
		o.Lower.Tests = opts.Tests
		rs, err := build.CompileFiles(ins, fixtureInterfaceSurface(o, fs))
		if err != nil {
			return nil, err
		}
		var out []gomtest.GeneratedFile
		for i, r := range rs {
			if r.Interface {
				continue // .gomi members produce no generated file
			}
			if r.Output == nil {
				return nil, fmt.Errorf("no output for %s: %s",
					fs[i].Path, renderDiags(r.Diagnostics, fs[i].Dir))
			}
			base := strings.TrimSuffix(fs[i].Path, ".gom")
			if syntax.IsTestOnlyFile(fs[i].Path) {
				if r.Output.TestSource != nil {
					out = append(out, gomtest.GeneratedFile{Path: base + ".go", Src: r.Output.TestSource})
				}
				continue
			}
			out = append(out, gomtest.GeneratedFile{Path: base + ".go", Src: r.Output.Source})
			if r.Output.TestSource != nil {
				out = append(out, gomtest.GeneratedFile{Path: base + "__internal_test.go", Src: r.Output.TestSource})
			}
		}
		return out, nil
	}
}

// renderDiags renders a member's diagnostics into a golden-failure
// message — the wire objects the spec suite compares, capped so a
// flood of errors stays readable.
func renderDiags(ds []diag.Diagnostic, dir string) string {
	if len(ds) == 0 {
		return "no diagnostics"
	}
	res := diag.NewDirResolver(dir)
	var b strings.Builder
	for i, d := range ds {
		if i == 3 {
			fmt.Fprintf(&b, " ... and %d more", len(ds)-3)
			break
		}
		if i > 0 {
			b.WriteString(", ")
		}
		if raw, err := diag.MarshalDiagnostic(d, res); err == nil {
			b.Write(raw)
		} else {
			fmt.Fprintf(&b, "%s %s", d.Code, d.Message)
		}
	}
	return b.String()
}

func TestSpec(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: %.2fs on last run, skipping in short mode", 3.56)
	}

	t.Parallel()

	gomtest.RunSpecTests(t, "", specCompile(goimport.New(&goimport.Config{Dir: "../.."})))
}

func TestGolden(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: %.2fs on last run, skipping in short mode", 1.01)
	}

	t.Parallel()

	gomtest.RunGoldenTests(t, "", goldenGenerate(goimport.New(&goimport.Config{Dir: "../.."})))
}

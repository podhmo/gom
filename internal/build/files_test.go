package build_test

// Package-unit driver tests: build.CompileFiles compiles one
// directory's .gom files as a unit — shared scope through
// resolve/check, per-file pattern/lower/codegen, and outputs are
// all-or-nothing when a member fails after the shared phases.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/lower"
	"github.com/podhmo/gom/internal/testbin"
)

func compileFiles(t *testing.T, srcs map[string]string) []*build.Result {
	t.Helper()
	return compileFilesOpt(t, srcs, &build.Options{})
}

func compileFilesOpt(t *testing.T, srcs map[string]string, opts *build.Options) []*build.Result {
	t.Helper()
	var ins []build.Input
	// deterministic input order for stable result indexing
	var names []string
	for n := range srcs {
		names = append(names, n)
	}
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	for _, n := range names {
		ins = append(ins, build.Input{Path: "pkg/" + n, Src: []byte(srcs[n])})
	}
	rs, err := build.CompileFiles(ins, opts)
	if err != nil {
		t.Fatalf("CompileFiles: %v", err)
	}
	return rs
}

func exportNames(names ...string) func(dir, pkg string) map[string]bool {
	return func(dir, pkg string) map[string]bool {
		out := map[string]bool{}
		for _, n := range names {
			out[n] = true
		}
		return out
	}
}

// A sibling `let` is a package-scope var: the other file reads it
// like a same-file one — through resolve's shared scope, check's
// shared env, and Core IR's Unit scope facts.
func TestCompileFilesSiblingLet(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nlet base = 41\n",
		"b.gom": "package m\n\nfn use () -> Int = base + 1\n",
	})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
		if r.Output == nil {
			t.Fatalf("result %d produced no output", i)
		}
	}
	if !strings.Contains(string(rs[1].Output.Source), "base") {
		t.Fatalf("b.go does not reference the sibling var:\n%s", rs[1].Output.Source)
	}
}

// A `let` bound to a sibling fn is a static alias — the wrapper
// lands in its own file's output and calls across files.
func TestCompileFilesSiblingAlias(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nfn twice (f: Int -> Int) (x: Int) -> Int = f (f x)\n",
		"b.gom": "package m\n\nlet alias = twice\nfn use () -> Int = alias (fn n -> n + 1) 0\n",
	})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
		if r.Output == nil {
			t.Fatalf("result %d produced no output", i)
		}
	}
}

// An exported sibling `let` is emitted capitalized by its declaring
// file; a reference from a sibling must spell the same exported
// name — codegen claims package names unit-wide from Core IR's
// Unit.Decls rather than re-deriving the export set per file.
func TestCompileFilesSiblingExportedName(t *testing.T) {
	var ins []build.Input
	for _, n := range []string{"a.gom", "b.gom"} {
		src := map[string]string{
			"a.gom": "package m\n\nlet answer = 42\n",
			"b.gom": "package m\n\nfn ask () -> Int = answer\n",
		}[n]
		ins = append(ins, build.Input{Path: "pkg/" + n, Src: []byte(src)})
	}
	rs, err := build.CompileFiles(ins, &build.Options{
		Exports: func(dir, pkg string) map[string]bool {
			return map[string]bool{"answer": true}
		},
	})
	if err != nil {
		t.Fatalf("CompileFiles: %v", err)
	}
	if !strings.Contains(string(rs[0].Output.Source), "var Answer") {
		t.Fatalf("a.go does not emit the exported var:\n%s", rs[0].Output.Source)
	}
	if !strings.Contains(string(rs[1].Output.Source), "Answer") ||
		strings.Contains(string(rs[1].Output.Source), "answer") {
		t.Fatalf("b.go does not reference the exported sibling name:\n%s", rs[1].Output.Source)
	}
}

// A binder may not steal a package name a sibling declares: the
// param `answer` mangles, the package reference keeps `answer` —
// before the unit-wide claim the binder took `answer` and the ref
// emitted `answer1`, which no file defines.
func TestCompileFilesSiblingNameBlockedByBinder(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nlet answer = 42\n",
		"b.gom": "package m\n\nfn shadowed (answer: Int) -> Int = answer\nfn ask () -> Int = answer\n",
	})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
	}
	b := string(rs[1].Output.Source)
	if !strings.Contains(b, "answer1") {
		t.Fatalf("b.go does not mangle the shadowing param:\n%s", b)
	}
	if !strings.Contains(b, "return answer\n") {
		t.Fatalf("b.go does not reference the sibling package var:\n%s", b)
	}
}

// A sibling `type Option` shadows the builtin package-wide: this
// file's references must emit the local Option_ variant names, not
// the stdlib option import — the builtin map is keyed by localT,
// which the unit pass fills from Unit.Types.
func TestCompileFilesSiblingTypeShadowsBuiltin(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\ntype Option =\n  | Yep (v: Int)\n  | Nope\n",
		"b.gom": "package m\n\nfn pick () -> Int = match Yep 1 {\n  Yep (v) -> v\n  Nope -> 0\n}\n",
	})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
	}
	b := string(rs[1].Output.Source)
	if strings.Contains(b, "stdlib/option") || strings.Contains(b, "option.") {
		t.Fatalf("b.go treats the sibling Option as the builtin:\n%s", b)
	}
	if !strings.Contains(b, "option_Yep") {
		t.Fatalf("b.go does not emit the local variant name:\n%s", b)
	}
}

// Hidden package-scope temporaries of non-trivial `let` patterns
// carry the file tag: sibling members share the emitted Go package's
// namespace, so two files each minting `var tmp1` collide at `go
// build` (`tmp1 redeclared`) even though gom build succeeds. The
// scratch-module build is the checker's real gate — the generated
// sources must compile together.
func TestCompileFilesTmpVarsDontCollide(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nlet _ = 40\ntype W = | W (x: Int) (y: Int)\nlet (a1, a2) = (1, 2)\nlet W wa wb = W 3 4\n",
		"b.gom": "package m\n\nlet _ = 41\nlet (b1, b2) = (5, 6)\nlet W _ _ = W 7 8\n",
	})
	gobin, err := lookupGo(t)
	if err != nil {
		t.Skip("no go toolchain on PATH")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gomod := "module e2e\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
		if r.Output == nil {
			t.Fatalf("result %d produced no output", i)
		}
		name := fmt.Sprintf("m%d.go", i)
		if err := os.WriteFile(filepath.Join(dir, name), r.Output.Source, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")
	cmd := testbin.GoCommand(t, gobin, dir, env, ".", "build", ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated package failed: %v\noutput: %s", err, out)
	}
}

// Two sibling files declaring `test "x"` would both emit
// `func TestX` into one Go package — the colliding base takes the
// file's fnv32a tag, so each file's emission stays deterministic and
// distinct. A name no sibling shares keeps the bare form.
func TestCompileFilesTestNameCollision(t *testing.T) {
	var ins []build.Input
	for _, n := range []string{"a.gom", "b.gom"} {
		src := map[string]string{
			"a.gom": "package m\n\ntest \"x\" {\n  assert true\n}\ntest \"only a\" {\n  assert true\n}\n",
			"b.gom": "package m\n\ntest \"x\" {\n  assert true\n}\n",
		}[n]
		ins = append(ins, build.Input{Path: "pkg/" + n, Src: []byte(src)})
	}
	rs, err := build.CompileFiles(ins, &build.Options{Lower: &lower.Env{Tests: true}})
	if err != nil {
		t.Fatalf("CompileFiles: %v", err)
	}
	var colliding, all []string
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
		if r.Output == nil {
			t.Fatalf("result %d produced no output", i)
		}
		for _, m := range r.Output.Tests {
			all = append(all, m.Func)
			if m.Name == "x" {
				colliding = append(colliding, m.Func)
			} else if m.Func != "TestOnlyA" {
				t.Errorf("unshared test name emitted as %q, want TestOnlyA", m.Func)
			}
		}
	}
	if len(all) != 3 {
		t.Fatalf("emitted test funcs = %v, want 3", all)
	}
	if len(colliding) != 2 || colliding[0] == colliding[1] {
		t.Fatalf("colliding test funcs = %v, want two distinct names", colliding)
	}
	for _, f := range colliding {
		if !strings.HasPrefix(f, "TestX_") {
			t.Errorf("colliding test name %q lacks the file-tag suffix", f)
		}
	}
}

// An exported `let foo` wants the Go name `Foo` — colliding with
// `type Foo`, which keeps its exact spelling: the value dedups to
// `Foo1`. The same rule holds whether both live in one file or in
// siblings — unit-wide claiming keeps the two files consistent.
func TestCompileFilesExportedLetVsTypeCollision(t *testing.T) {
	var ins []build.Input
	for _, n := range []string{"a.gom", "b.gom"} {
		src := map[string]string{
			"a.gom": "package m\n\ntype Foo = { x: Int }\n",
			"b.gom": "package m\n\nlet foo = { x = 1 }\n",
		}[n]
		ins = append(ins, build.Input{Path: "pkg/" + n, Src: []byte(src)})
	}
	rs, err := build.CompileFiles(ins, &build.Options{
		Exports: func(dir, pkg string) map[string]bool {
			return map[string]bool{"foo": true, "Foo": true}
		},
	})
	if err != nil {
		t.Fatalf("CompileFiles: %v", err)
	}
	var bSrc string
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
		if r.Output == nil {
			t.Fatalf("result %d produced no output", i)
		}
		if ins[i].Path == "pkg/b.gom" {
			bSrc = string(r.Output.Source)
		}
	}
	if !strings.Contains(bSrc, "var Foo1 Foo") {
		t.Fatalf("exported `let foo` did not dedup against `type Foo`:\n%s", bSrc)
	}
	if strings.Contains(bSrc, "var Foo ") {
		t.Fatalf("the type's name leaked onto the value:\n%s", bSrc)
	}
	// And a.gom's `type Foo` still emits verbatim.
	aSrc := string(rs[0].Output.Source)
	if !strings.Contains(aSrc, "type Foo int64") {
		t.Fatalf("the type lost its exact name:\n%s", aSrc)
	}
}

// The same collision inside a single file — the exported value
// dedups against the type the same way.
func TestCompileExportedLetVsTypeCollisionSingleFile(t *testing.T) {
	r := compile(t, `package m

type Foo = { x: Int }

let foo = { x = 1 }
`, &build.Options{
		Exports: func(dir, pkg string) map[string]bool {
			return map[string]bool{"foo": true, "Foo": true}
		},
	})
	if r.Diagnostics.HasError() {
		t.Fatalf("diagnostics: %v", r.Diagnostics)
	}
	src := string(r.Output.Source)
	if !strings.Contains(src, "var Foo1 Foo") || !strings.Contains(src, "type Foo int64") {
		t.Fatalf("collision not resolved — want `var Foo1` + `type Foo`:\n%s", src)
	}
}

// Pattern/lower failures are unit failures: no member's output may
// be written while a sibling fails after the shared phases — a
// partial package would emit code referencing decls that never
// materialized.
func TestCompileFilesNoPartialOutputs(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nfn f () -> Int = 1\n",
		// non-exhaustive match: a pattern error, after the shared
		// resolve/check succeeded.
		"b.gom": "package m\n\ntype T =\n  | A\n  | B\n\nfn g (t: T) -> Int = match t {\n  A -> 1\n}\n",
	})
	var anyDiag bool
	for i, r := range rs {
		if r.Output != nil {
			t.Fatalf("result %d kept its output though a package member failed", i)
		}
		anyDiag = anyDiag || r.Diagnostics.HasError()
	}
	if !anyDiag {
		t.Fatal("expected the pattern failure to surface on a member result")
	}
}

// Package initialization is a unit property, not a file property:
// `let x = y + 1` in a.gom and `let y = x + 1` in b.gom is the same
// variable cycle Go reports ("x refers to y; y refers to x"), so
// the unit pass must report E0907 against the .gom bindings of both
// files — before the generated package reaches `go build`
// (docs/decisions/2026-11-05-package-initialization-order.md).
func TestCompileFilesInitCycleAcrossSiblings(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nlet x = y + 1\n",
		"b.gom": "package m\n\nlet y = x + 1\n",
	})
	var saw []string
	for i, r := range rs {
		if r.Output != nil {
			t.Fatalf("result %d kept its output though the package has an init cycle", i)
		}
		for _, d := range r.Diagnostics {
			if d.Code == "E0907" {
				saw = append(saw, d.Span.File+": "+d.Message)
				if strings.Contains(d.Message, "tmp") {
					t.Errorf("diagnostic leaked a generated name: %s", d.Message)
				}
			}
		}
	}
	if len(saw) != 2 {
		t.Fatalf("E0907 count = %d, want 2 (one per var on the cycle): %v", len(saw), saw)
	}
	// Each var on the cycle reports at its own file's span.
	if !strings.HasPrefix(saw[0], "pkg/a.gom") || !strings.Contains(saw[0], "`x`") {
		t.Fatalf("a.gom's diagnostic = %q, want an x-cycle message at a.gom", saw[0])
	}
	if !strings.HasPrefix(saw[1], "pkg/b.gom") || !strings.Contains(saw[1], "`y`") {
		t.Fatalf("b.gom's diagnostic = %q, want a y-cycle message at b.gom", saw[1])
	}
}

// The cross-file cycle also closes through a function body:
// `let y = f 0` runs `f` during package initialization while `f`'s
// body reads `y` back — a cycle with its two ends in different
// files (var `y` in b.gom, function `f` in a.gom). The old
// per-file pass could not see either edge; the unit pass reports
// one E0907 for `y`, matching `go build`'s "y refers to f, f
// refers to y".
func TestCompileFilesInitCycleThroughSiblingFn(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nfn f (n: Int) -> Int = if n == 0 { y } else { n }\n",
		"b.gom": "package m\n\nlet y = f 0\n",
	})
	var saw []string
	for i, r := range rs {
		for _, d := range r.Diagnostics {
			if d.Code == "E0907" {
				saw = append(saw, d.Span.File+": "+d.Message)
			}
		}
		if r.Output != nil {
			t.Fatalf("result %d kept its output though the package has an init cycle", i)
		}
	}
	if len(saw) != 1 {
		t.Fatalf("E0907 count = %d, want 1 (only `y` is a variable on the cycle): %v", len(saw), saw)
	}
	if !strings.HasPrefix(saw[0], "pkg/b.gom") || !strings.Contains(saw[0], "`f`") {
		t.Fatalf("diagnostic = %q, want a y-through-f cycle message at b.gom", saw[0])
	}
}

// A cross-file cycle can also route through a hidden lowering
// temporary: `let (x, _) = ...` mints a package var whose DiagName
// is the `let` spelling. The unit pass must report the tmp by that
// user vocabulary — never a generated `tmpN` name — while still
// attributing the real variables' diagnostics to their own files.
func TestCompileFilesInitCycleThroughHiddenTmp(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nlet (x, _) = (y + 1, 0)\n",
		"b.gom": "package m\n\nlet y = x + 1\n",
	})
	var saw []string
	namedTmp := false
	for i, r := range rs {
		for _, d := range r.Diagnostics {
			if d.Code != "E0907" {
				continue
			}
			saw = append(saw, d.Span.File+": "+d.Message)
			if strings.Contains(d.Message, "tmp") {
				t.Errorf("diagnostic leaked a generated name: %s", d.Message)
			}
			if strings.Contains(d.Message, "`let (x, _)`") {
				namedTmp = true
			}
		}
		if r.Output != nil {
			t.Fatalf("result %d kept its output though the package has an init cycle", i)
		}
	}
	if len(saw) != 3 {
		t.Fatalf("E0907 count = %d, want 3 (x, the hidden let-tmp, y): %v", len(saw), saw)
	}
	if !namedTmp {
		t.Errorf("no diagnostic named the destructure by user vocabulary: %v", saw)
	}
}

// Not every cross-file reference is a cycle: `x` in a.gom reads
// `y` from b.gom, and `y` is dependency-free — the package
// initializes `y` first and compiles cleanly. The unit pass must
// not over-report.
func TestCompileFilesSiblingInitOrderOK(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\nlet x = y + 1\n",
		"b.gom": "package m\n\nlet y = 41\n",
	})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
		if r.Output == nil {
			t.Fatalf("result %d produced no output", i)
		}
	}
}

// @tailrec's R4 (the marked function's SCC is itself alone) is a
// unit property like the init-cycle graph: a.gom's `even` calling
// b.gom's `odd` while `odd` calls `even` back is the same
// stack-growing cycle Go cannot turn into a loop. The file-local
// graph could not see the closing edge in b.gom; the unit pass
// reports E0904 at a.gom's marked `fn even`.
func TestCompileFilesTailRecMutualAcrossSiblings(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		// `even` self-recurses in tail position (R1 is met) *and*
		// calls `odd`, which calls `even` back — the mutual cycle
		// only R4 rejects.
		"a.gom": "package m\n\n@tailrec fn even (n: Int) -> Bool = if n < 0 { even (0 - n) } else { if n == 0 { true } else { odd (n - 1) } }\n",
		"b.gom": "package m\n\nfn odd (n: Int) -> Bool = if n == 0 { false } else { even (n - 1) }\n",
	})
	var mutual *diag.Diagnostic
	for i, r := range rs {
		if r.Output != nil {
			t.Fatalf("result %d kept its output though the package has mutual recursion", i)
		}
		for _, d := range r.Diagnostics {
			if d.Code == "E0904" {
				dd := d
				mutual = &dd
			}
		}
	}
	if mutual == nil {
		t.Fatalf("no E0904; results = %v", rs)
	}
	if mutual.Span.File != "pkg/a.gom" {
		t.Errorf("E0904 span file = %q, want pkg/a.gom", mutual.Span.File)
	}
	if mutual.Data["fn"] != "even" || mutual.Data["through"] != "odd" {
		t.Errorf("E0904 data = %v, want fn=even through=odd", mutual.Data)
	}
	path, _ := mutual.Data["path"].([]string)
	if fmt.Sprint(path) != "[even odd even]" {
		t.Errorf("E0904 data[path] = %v", path)
	}
}

// The cross-file R4 cycle also routes through a sibling `let`:
// b.gom's `let g = even` is a package-level VarDecl node — f's
// CallFunc on `g` and the initializer's FuncRef on `even` close
// the cycle across the file boundary.
func TestCompileFilesTailRecMutualThroughSiblingLet(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\n@tailrec fn even (n: Int) -> Bool = if n < 0 { even (0 - n) } else { if n == 0 { true } else { g (n - 1) } }\n",
		"b.gom": "package m\n\nlet g = even\n",
	})
	var sawE0904 bool
	for i, r := range rs {
		if r.Output != nil {
			t.Fatalf("result %d kept its output though the package has mutual recursion", i)
		}
		for _, d := range r.Diagnostics {
			if d.Code == "E0904" {
				sawE0904 = true
				if d.Span.File != "pkg/a.gom" {
					t.Errorf("E0904 span file = %q, want pkg/a.gom", d.Span.File)
				}
			}
		}
	}
	if !sawE0904 {
		t.Fatalf("no E0904; results = %v", rs)
	}
}

// A sibling call that does not close a cycle is fine: `even` is
// genuinely tail-recursive and `bump` never calls back, so R4 finds
// no partner and the package compiles.
func TestCompileFilesTailRecSiblingCallOK(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\n@tailrec fn even (n: Int) -> Bool = if n == 0 { true } else { even (bump n) }\n",
		"b.gom": "package m\n\nfn bump (n: Int) -> Int = n - 1\n",
	})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
		if r.Output == nil {
			t.Fatalf("result %d produced no output", i)
		}
	}
}

// Inputs other than .gom (a .gomi in the batch) compile
// independently of the package unit and keep their own results.
func TestCompileFilesInterfaceInput(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"m.gom":  "package m\n\nfn f () -> Int = 1\n",
		"m.gomi": "package m\n\nfn f () -> Int\n",
	})
	if len(rs) != 2 {
		t.Fatalf("got %d results, want 2", len(rs))
	}
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
	}
}

// `type TestX` claims the name `test "x"` predicts for its func —
// the eviction warns W0602 and the test emits `TestX2`. Two decls
// emitting one name verbatim (`Foo_Bar`/`FooBar` → `FooBar`) are
// the error E0608: the generated package would not compile, so the
// build withholds it.
func TestCompileFilesEmitNameCollisions(t *testing.T) {
	src := "package m\n\ntype TestX = { v: Int }\n\n" +
		"test \"x\" {\n  assert true\n}\n"
	rs, err := build.CompileFiles(
		[]build.Input{{Path: "pkg/a.gom", Src: []byte(src)}},
		&build.Options{Lower: &lower.Env{Tests: true}, Exports: exportNames("TestX")})
	if err != nil {
		t.Fatalf("CompileFiles: %v", err)
	}
	var w0602 bool
	for _, d := range rs[0].Diagnostics {
		w0602 = w0602 || d.Code == "W0602"
	}
	if !w0602 {
		t.Errorf("no W0602 for the TestX eviction: %v", rs[0].Diagnostics)
	}
	got := map[string]string{}
	for _, n := range rs[0].Output.EmitNames {
		got[n.GomName] = n.Name
	}
	if got["x"] != "TestX2" {
		t.Errorf("test emits %q, want TestX2", got["x"])
	}
}

// Two decls emitting one name verbatim (`Foo_Bar`/`FooBar` →
// `FooBar`) are the error E0608: the generated package would not
// compile, so the build withholds the whole unit's output.
func TestCompileFilesEmitNameCollisionsVerbatimDup(t *testing.T) {
	src := "package m\n\ntype Foo_Bar = { x: Int }\ntype FooBar = { y: Int }\n\n" +
		"fn main () -> Unit = ()\n"
	rs, err := build.CompileFiles(
		[]build.Input{{Path: "pkg/a.gom", Src: []byte(src)}},
		&build.Options{Exports: exportNames("Foo_Bar", "FooBar")})
	if err != nil {
		t.Fatalf("CompileFiles: %v", err)
	}
	var e0608 bool
	for _, d := range rs[0].Diagnostics {
		e0608 = e0608 || d.Code == "E0608"
	}
	if !e0608 {
		t.Errorf("no E0608 for the Foo_Bar/FooBar verbatim collision: %v", rs[0].Diagnostics)
	}
	if rs[0].Output != nil {
		t.Errorf("verbatim dup still emits output — want withheld")
	}
	// The emit listing survives the withheld output — `gom dump
	// -phase=emit` reads it to name the collision.
	got := map[string]string{}
	for _, n := range rs[0].EmitNames {
		got[n.GomName] = n.Name
	}
	if got["Foo_Bar"] != "FooBar" || got["FooBar"] != "FooBar" {
		t.Errorf("withheld EmitNames = %v, want both claimants listed as FooBar", got)
	}
}

// The same verbatim collision across file boundaries fails the
// whole package: the generated Go files share one package scope,
// so withholding only the colliding members would emit files
// referencing declarations that never materialized — the clean
// sibling c.gom loses its output too.
func TestCompileFilesEmitNameCollisionsVerbatimDupCrossFile(t *testing.T) {
	rs, err := build.CompileFiles(
		[]build.Input{
			{Path: "pkg/a.gom", Src: []byte("package pkg\n\ntype Foo_Bar = { x: Int }\n")},
			{Path: "pkg/b.gom", Src: []byte("package pkg\n\ntype FooBar = { y: Int }\n")},
			{Path: "pkg/c.gom", Src: []byte("package pkg\n\nfn c () -> Int = 1\n")},
		},
		&build.Options{Exports: exportNames("Foo_Bar", "FooBar")})
	if err != nil {
		t.Fatalf("CompileFiles: %v", err)
	}
	if len(rs) != 3 {
		t.Fatalf("got %d results, want 3", len(rs))
	}
	var e0608 bool
	for i, r := range rs {
		for _, d := range r.Diagnostics {
			e0608 = e0608 || d.Code == "E0608"
		}
		if r.Output != nil {
			t.Errorf("result %d still emits output — unit failure withholds every member", i)
		}
	}
	if !e0608 {
		t.Errorf("no E0608 for the cross-file Foo_Bar/FooBar collision")
	}
}

// A sibling `@test` helper reserves its Go name only when the
// package compiles with tests: under `gom test` it claims
// `myHelper` and the local `my_helper` loses to `myHelper1`
// (W0602, deduplicated across the member files); under `gom
// build` the helper is absent from output entirely, so the
// local decl keeps the name with no warning.
func TestCompileFilesEmitNameCollisionsTestOnlySibling(t *testing.T) {
	srcs := map[string]string{
		"a.gom": "package m\n\nfn my_helper () -> Int = 1\n",
		"b.gom": "package m\n\n@test fn myHelper () -> Int = 2\n",
	}
	var ins []build.Input
	for _, n := range []string{"a.gom", "b.gom"} {
		ins = append(ins, build.Input{Path: "pkg/" + n, Src: []byte(srcs[n])})
	}

	rs, err := build.CompileFiles(ins, &build.Options{})
	if err != nil {
		t.Fatalf("CompileFiles (build): %v", err)
	}
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("build result %d diagnostics: %v", i, r.Diagnostics)
		}
		for _, d := range r.Diagnostics {
			if d.Code == "W0602" {
				t.Errorf("result %d: W0602 under gom build: %v", i, d)
			}
		}
	}
	for _, n := range rs[0].Output.EmitNames {
		if n.GomName == "my_helper" && n.Name != "myHelper" {
			t.Errorf("my_helper emits %q under build, want myHelper", n.Name)
		}
	}

	rs, err = build.CompileFiles(ins, &build.Options{Lower: &lower.Env{Tests: true}})
	if err != nil {
		t.Fatalf("CompileFiles (test): %v", err)
	}
	w0602 := 0
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("test result %d diagnostics: %v", i, r.Diagnostics)
		}
		for _, d := range r.Diagnostics {
			if d.Code == "W0602" {
				w0602++
			}
		}
	}
	if w0602 != 1 {
		t.Errorf("W0602 count = %d, want 1 (deduplicated across files)", w0602)
	}
	for _, n := range rs[0].Output.EmitNames {
		if n.GomName == "my_helper" && n.Name != "myHelper1" {
			t.Errorf("my_helper emits %q under test, want myHelper1", n.Name)
		}
	}
}

// The emit listing names the whole package the file's allocation
// sees — a sibling sum's variant structs and sealing marker are
// claimed alongside its type name, not just the decls local to
// this file.
func TestCompileFilesEmitNamesSiblingSum(t *testing.T) {
	rs := compileFilesOpt(t, map[string]string{
		"a.gom": "package m\n\nfn f () -> Int = 1\n",
		"b.gom": "package m\n\ntype T = | Some Int\n",
	}, &build.Options{Exports: exportNames("T")})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
	}
	got := map[string][]string{}
	for _, n := range rs[0].Output.EmitNames {
		got[n.GomName] = append(got[n.GomName], n.Kind+":"+n.Name)
	}
	has := func(gom, want string) bool {
		for _, e := range got[gom] {
			if e == want {
				return true
			}
		}
		return false
	}
	if !has("T.Some", "variant:T_Some") {
		t.Errorf("sibling variant missing: %v", got)
	}
	if !has("T", "marker:isT") || !has("T", "type:T") {
		t.Errorf("sibling type/marker missing: %v", got["T"])
	}
}

// Two colliding variants of one sum type report E0608 exactly
// once — the owning file reports at the variants' span; sibling
// files claim the same struct names from UnitScope.Sums but must
// not emit an unlocated copy. The collision withholds every
// member's output: the package cannot compile.
func TestCompileFilesEmitNameCollisionsSiblingSumDup(t *testing.T) {
	rs := compileFilesOpt(t, map[string]string{
		"a.gom": "package m\n\ntype T = | Some_Opt Int | SomeOpt Int\n",
		"b.gom": "package m\n\nfn f () -> Int = 1\n",
	}, &build.Options{Exports: exportNames("T")})
	var e0608 []diag.Diagnostic
	for i, r := range rs {
		for _, d := range r.Diagnostics {
			if d.Code == "E0608" {
				e0608 = append(e0608, d)
			}
		}
		if r.Output != nil {
			t.Errorf("result %d still emits output — want withheld", i)
		}
	}
	if len(e0608) != 1 {
		t.Fatalf("E0608 count = %d, want 1: %v", len(e0608), e0608)
	}
	if e0608[0].Span.File != "pkg/a.gom" {
		t.Errorf("E0608 span file = %q, want pkg/a.gom", e0608[0].Span.File)
	}
}

// A verbatim collision across member files reports at each file's
// own decl: a.gom's `Foo_Bar` and b.gom's `FooBar` each claim
// `FooBar` verbatim, so each codegen run sees a local claimant and
// reports E0608 — sibling↔sibling suppression only silences
// uninvolved third files, never the pair itself.
func TestCompileFilesEmitNameCollisionsCrossFile(t *testing.T) {
	rs := compileFilesOpt(t, map[string]string{
		"a.gom": "package m\n\ntype Foo_Bar = { x: Int }\n",
		"b.gom": "package m\n\ntype FooBar = { y: Int }\n",
		"c.gom": "package m\n\nfn f () -> Int = 1\n",
	}, &build.Options{Exports: exportNames("Foo_Bar", "FooBar")})
	byFile := map[string]int{}
	for _, r := range rs {
		for _, d := range r.Diagnostics {
			if d.Code == "E0608" {
				byFile[d.Span.File]++
			}
		}
		if r.Output != nil {
			t.Errorf("result still emits output — want withheld")
		}
	}
	for _, f := range []string{"pkg/a.gom", "pkg/b.gom"} {
		if byFile[f] != 1 {
			t.Errorf("E0608 at %s = %d, want 1: %v", f, byFile[f], byFile)
		}
	}
	if byFile["pkg/c.gom"] != 0 {
		t.Errorf("uninvolved file reports E0608: %v", byFile)
	}
}

func TestCompileFilesWarnsUnknownDirectiveInMultiFileUnit(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\n//gom:future fn answer () -> Int\nfn answer () -> Int = 42\n",
		"b.gom": "package m\n\nfn use () -> Int = answer()\n",
	})
	var found bool
	for _, r := range rs {
		for _, d := range r.Diagnostics {
			if d.Code == "W0004" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("no W0004 in multi-file CompileFiles results: %#v", rs)
	}
}

// A concrete instantiation written only in a sibling record field still
// uses the declaring file's constructor shape: Unit.Sums carries the
// sibling sum's payload fields for metadata emission.
func TestCompileFilesADTMetadataSiblingSumInstantiation(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\ntype Box a = | Boxed (v: a) | Nada\n",
		"b.gom": "package m\n\ntype Node = { next: Box Int }\n",
	})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
	}
	got := string(rs[0].Output.Source)
	if !strings.Contains(got, "RegisterADTConstructors(") {
		t.Fatalf("unit metadata owner lacks sibling-shaped Box[Int] constructor metadata:\n%s", got)
	}
	if !strings.Contains(got, "Boxed") || !strings.Contains(got, "Nada") {
		t.Fatalf("unit metadata owner metadata is incomplete:\n%s", got)
	}
	if strings.Contains(string(rs[1].Output.Source), "RegisterADTConstructors(") {
		t.Fatalf("sibling file duplicates the unit's Box[Int] constructor metadata:\n%s", rs[1].Output.Source)
	}
}

// Concrete ADT instantiation overlays are package-unit metadata, not
// per-file facts: two files using the same Box[Int] share one emitted
// registration, anchored in the unit's first production file.
func TestCompileFilesADTMetadataInstantiationEmittedOncePerUnit(t *testing.T) {
	rs := compileFiles(t, map[string]string{
		"a.gom": "package m\n\ntype Box a = | Boxed (v: a) | Nada\n",
		"b.gom": "package m\n\nfn left () -> Box Int = Boxed 1\n",
		"c.gom": "package m\n\nfn right () -> Box Int = Nada\n",
	})
	for i, r := range rs {
		if r.Diagnostics.HasError() {
			t.Fatalf("result %d diagnostics: %v", i, r.Diagnostics)
		}
		if r.Output == nil {
			t.Fatalf("result %d produced no output", i)
		}
	}
	counts := make([]int, len(rs))
	total := 0
	for i, r := range rs {
		counts[i] = strings.Count(string(r.Output.Source), "RegisterADTConstructors(")
		total += counts[i]
	}
	if total != 1 || counts[0] != 1 {
		t.Fatalf("Box[Int] registration counts per file = %v (total %d), want [1 0 0]", counts, total)
	}
}

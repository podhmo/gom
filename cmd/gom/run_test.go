package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/testbin"
)

const runMainGom = `package main

import go "fmt"
import go "os"

fn main () -> Unit = {
  let _ = fmt.Println "argc" (List.length (Go.conv os.Args : List String))
  os.Exit (if List.length (Go.conv os.Args : List String) > 2 { 7 } else { 0 })
  ()
}
`

// TestRunExecutes: `gom run` compiles, links and execs the package —
// program output reaches stdout unadorned, args after "--" reach
// argv, and the child's exit code is the command's.
func TestRunExecutes(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	dir := writeFiles(t, map[string]string{"m.gom": runMainGom})
	testModule(t, dir)

	code, out, _ := invoke("run", filepath.Join(dir, "m.gom"), "--", "a", "b")
	if code != 7 {
		t.Fatalf("exit = %d, want 7 (the program's own)", code)
	}
	if !strings.Contains(out, "argc 3") {
		t.Fatalf("stdout = %q, want program output (binary + a + b = argc 3)", out)
	}
}

// TestRunModuleLocalDependency: `gom run` discovers a same-module
// .gom import transitively, emits that package beside its sources,
// and links the single user-facing main package in one invocation.
func TestRunModuleLocalDependency(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go toolchain on PATH")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	copyFixture(t, filepath.Join(root, "testdata", "multifile"), dir)
	if !goAtLeast(gobin, dir, 1, 27) {
		t.Skip("fixture requires go >= 1.27 (testdata/multifile/go.mod)")
	}
	gomodPath := filepath.Join(dir, "go.mod")
	gomod, err := os.ReadFile(gomodPath)
	if err != nil {
		t.Fatal(err)
	}
	gomod = []byte(strings.ReplaceAll(string(gomod), "=> ../..", "=> "+root))
	if err := os.WriteFile(gomodPath, gomod, 0o644); err != nil {
		t.Fatal(err)
	}

	code, out, errout := invoke("run", filepath.Join(dir, "gomapp"))
	if code != 0 {
		t.Fatalf("gom run: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	want := "12.56636\ncircle 4\n2\n6.28318\n[]\n[]\n7\n"
	if out != want {
		t.Fatalf("gom run stdout = %q, want %q", out, want)
	}
	for _, rel := range []string{"shapes/shapes.go", "shapes/ops.go", "gomapp/main.go"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatalf("expected generated file %s: %v", rel, err)
		}
	}
}

// TestRunReleasesGomiCacheBeforeChild: a successful run must not carry
// compile-time dependency .gomi bytes while it waits for the child.
func TestRunReleasesGomiCacheBeforeChild(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go toolchain on PATH")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	copyFixture(t, filepath.Join(root, "testdata", "multifile"), dir)
	if !goAtLeast(gobin, dir, 1, 27) {
		t.Skip("fixture requires go >= 1.27 (testdata/multifile/go.mod)")
	}
	gomodPath := filepath.Join(dir, "go.mod")
	gomod, err := os.ReadFile(gomodPath)
	if err != nil {
		t.Fatal(err)
	}
	gomod = []byte(strings.ReplaceAll(string(gomod), "=> ../..", "=> "+root))
	if err := os.WriteFile(gomodPath, gomod, 0o644); err != nil {
		t.Fatal(err)
	}

	called := false
	var stdout, stderr strings.Builder
	countEntries := func(cache *gomiSourceCache) int {
		entries := 0
		cache.sources.Range(func(_, _ any) bool {
			entries++
			return true
		})
		return entries
	}
	beforeRelease, beforeStart := -1, -1
	code := runGomRunWithHooks(
		[]string{filepath.Join(dir, "gomapp")}, &stdout, &stderr,
		&runChildHooks{
			beforeRelease: func(cache *gomiSourceCache) {
				called = true
				beforeRelease = countEntries(cache)
			},
			beforeStart: func(cache *gomiSourceCache) {
				beforeStart = countEntries(cache)
			},
		})
	if !called || beforeStart < 0 {
		t.Fatal("cache-release hooks were not called")
	}
	if beforeRelease == 0 {
		t.Fatal("compile did not populate the dependency .gomi cache")
	}
	if beforeStart != 0 {
		t.Errorf("gom run child starts with %d cached .gomi sources", beforeStart)
	}
	if code != 0 {
		t.Fatalf("gom run: exit %d; stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

// TestRunPanicRewriteAddsGomColumn: a crashed child's stderr stays the
// program's stderr (no diagnostic stream), but gom rewrites the panic
// frames it can resolve through the source map from file:line to
// file:line:col. The PC trailer stays — `gom run` has no separate raw
// trace copy from which that evidence could be recovered.
func TestRunPanicRewriteAddsGomColumn(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	dir := writeFiles(t, map[string]string{
		"m.gom": `package main

fn main () -> Unit = {
  let x = 0
  ignore (1 / x)
  ()
}
`,
	})
	testModule(t, dir)

	code, out, errout := invoke("run", filepath.Join(dir, "m.gom"))
	if code != 2 {
		t.Fatalf("exit = %d, want the panic exit 2; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(errout, "panic: runtime error: integer divide by zero") {
		t.Fatalf("stderr missing the panic head: %q", errout)
	}
	if !strings.Contains(errout, "m.gom:5:11 +0x") {
		t.Fatalf("stderr missing the column-carrying .gom frame: %q", errout)
	}
	if strings.Contains(errout, "m.gom:5 +0x") {
		t.Fatalf("stderr kept the unrewritten .gom frame: %q", errout)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want no compiler message stream", out)
	}
}

// TestRunTodoPanicMessageIncludesPosition: the todo hole carries its
// exact position in the panic payload itself, so the position survives
// even when the runtime frame inverse is ambiguous (here the whole
// one-line function claims the same line as the hole).
func TestRunTodoPanicMessageIncludesPosition(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	dir := writeFiles(t, map[string]string{
		"m.gom": `package main

fn boom () -> Int = todo ()

fn main () -> Unit = {
  ignore (boom ())
  ()
}
`,
	})
	testModule(t, dir)

	code, _, errout := invoke("run", filepath.Join(dir, "m.gom"))
	if code != 2 {
		t.Fatalf("exit = %d, want the panic exit 2; stderr=%q", code, errout)
	}
	if !strings.Contains(errout, "panic: gom: todo at ") || !strings.Contains(errout, "m.gom:3:21") {
		t.Fatalf("stderr missing the positioned todo message: %q", errout)
	}
}

// TestRunCompileFailure: a .gom that fails checking reports the
// usual message stream and does not run.
func TestRunCompileFailure(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"m.gom": "package main\n\nfn main () -> Unit = oops\n",
	})
	testModule(t, dir)

	code, out, _ := invoke("run", filepath.Join(dir, "m.gom"))
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	var sawDiag, sawSummary bool
	for _, l := range jsonLines(t, out) {
		if l["kind"] == "diagnostic" {
			sawDiag = true
		}
		if l["kind"] == "summary" {
			sawSummary = true
			if l["ok"] != false {
				t.Fatalf("summary ok = %v", l["ok"])
			}
		}
	}
	if !sawDiag || !sawSummary {
		t.Fatalf("stream missing diagnostic/summary: %q", out)
	}
}

// TestRunNotMain: a package that is not `package main` is refused
// before the link step — `go run` has the same restriction.
func TestRunNotMain(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: gom info + compile, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	dir := writeFiles(t, map[string]string{
		"lib/f.gom": "package lib\n\nfn f () -> Int = 1\n",
	})
	testModule(t, dir)
	// Non-main packages carry a .gomi contract — draft it so the
	// compile itself is clean and the refusal is the main check.
	if code, out, _ := invoke("info", filepath.Join(dir, "lib", "f.gom")); code != 0 {
		t.Fatalf("gom info exit = %d: %q", code, out)
	}

	code, _, errOut := invoke("run", filepath.Join(dir, "lib", "f.gom"))
	if code != 2 {
		t.Fatalf("exit = %d, want 2; err=%q", code, errOut)
	}
	if !strings.Contains(errOut, "not a package main") {
		t.Fatalf("stderr = %q", errOut)
	}
}

// TestRunMultipleDirs: inputs spanning several directories name
// several packages — refused like `go run` refusing ./a ./b.
func TestRunMultipleDirs(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"a/m.gom": "package main\n\nfn main () -> Unit = ()\n",
		"b/m.gom": "package main\n\nfn main () -> Unit = ()\n",
	})

	code, _, errOut := invoke("run", filepath.Join(dir, "a"), filepath.Join(dir, "b"))
	if code != 2 {
		t.Fatalf("exit = %d, want 2; err=%q", code, errOut)
	}
	if !strings.Contains(errOut, "single package directory") {
		t.Fatalf("stderr = %q", errOut)
	}
}

// TestRunBuildErrorFoldsSpan: a package gom accepts but `go build`
// rejects — via a sibling Go file whose //line directive names the
// .gom input — folds the link failure back onto the .gom span, the
// same fold `gom build -go` uses.
func TestRunBuildErrorFoldsSpan(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build invocation, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	dir := writeFiles(t, map[string]string{
		"m.gom": "package main\n\nfn f () -> Int = 1\nfn main () -> Unit = { ignore (f ()); () }\n",
		"z.go":  "package main\n\n//line m.gom:2\nvar _ int = \"not-an-int\"\n",
	})
	testModule(t, dir)

	code, out, _ := invoke("run", filepath.Join(dir, "m.gom"))
	if code == 0 {
		t.Fatalf("exit = %d, want failure; out=%q", code, out)
	}
	var saw bool
	for _, l := range jsonLines(t, out) {
		if l["kind"] != "diagnostic" {
			continue
		}
		if l["source"] != "go" {
			continue
		}
		span, _ := l["span"].(map[string]any)
		if span == nil || span["file"] != filepath.Join(dir, "m.gom") {
			t.Fatalf("diagnostic lost the .gom span: %v", l)
		}
		saw = true
	}
	if !saw {
		t.Fatalf("no go-source diagnostic folded: %q", out)
	}
}

// TestRunNativeScope: Scope bodies lowered to native Go defers (SC-3)
// behave like their runtime-stack twins — each `_rt` function first
// hands its Scope to a helper, which keeps SC-1's rt.Scope path.
func TestRunNativeScope(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	src, err := os.ReadFile(filepath.Join("testdata", "native_scope.gom"))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{"m.gom": string(src)})
	testModule(t, dir)

	code, out, errout := invoke("run", filepath.Join(dir, "m.gom"))
	if code != 0 {
		t.Fatalf("exit = %d; stderr=%q stdout=%q", code, errout, out)
	}
	want := "body\nb\na\n1\nbody\na\n1\nplain\nerr e2\ne1\nrollback\nerr body\nerr close\n4\n2\n"
	if out != "== native\n"+want+"== runtime\n"+want+"== fn result\n41 42 43\n" {
		t.Errorf("stdout = %q, want both sections %q", out, want)
	}
}

// TestRunOutsideModuleSynthesizesScratch: with no enclosing go.mod,
// `gom run` still compiles and executes by supplying an invocation-scoped
// scratch module. The temporary go.mod is removed afterward.
func TestRunOutsideModuleSynthesizesScratch(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	dir := writeFiles(t, map[string]string{
		"m.gom": `package main

import go "fmt"

fn main () -> Unit = {
  ignore (fmt.Println "outside")
  ()
}
`,
	})

	code, out, errout := invoke("run", filepath.Join(dir, "m.gom"))
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout=%q stderr=%q", code, out, errout)
	}
	if out != "outside\n" {
		t.Fatalf("stdout = %q", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); !os.IsNotExist(err) {
		t.Fatalf("scratch go.mod remained or stat failed: %v", err)
	}
}

// TestLocalDevelopmentBinaryRunAndInitOffline: a binary built from an
// unpublished source checkout must bootstrap through that checkout rather
// than treating its VCS pseudo-version as a released module dependency.
// The explicit-source environment is empty here: the compiler finds the
// checkout embedded in its own build metadata.
func TestLocalDevelopmentBinaryRunAndInitOffline(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: builds gom, then runs go build + exec, skipping in short mode")
	}

	haveGo(t)
	root := mustRepoRoot(t)
	bin := filepath.Join(t.TempDir(), "gom")
	build := testbin.GoCommand(t, "go", root, nil, "./cmd/gom", "build", "-o", bin, "./cmd/gom")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build local gom binary: %v\n%s", err, out)
	}

	env := replaceEnv(os.Environ(), "GOM_TOOLCHAIN_ROOT", "")
	env = replaceEnv(env, "GOPROXY", "off")
	env = replaceEnv(env, "GOSUMDB", "off")
	env = replaceEnv(env, "GOWORK", "off")
	env = replaceEnv(env, "GOMODCACHE", isolatedModCache(t))

	dir := writeFiles(t, map[string]string{
		"m.gom": `package main

import go "fmt"

fn main () -> Unit = {
  ignore (fmt.Println "offline")
  ()
}
`,
	})
	runCmd := testbin.Command(bin, "run", filepath.Join(dir, "m.gom"))
	runCmd.Dir = dir
	runCmd.Env = env
	if out, err := runCmd.CombinedOutput(); err != nil {
		t.Fatalf("offline module-external run: %v\n%s", err, out)
	} else if string(out) != "offline\n" {
		t.Fatalf("offline run output = %q", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); !os.IsNotExist(err) {
		t.Fatalf("scratch go.mod remained or stat failed: %v", err)
	}

	initDir := filepath.Join(t.TempDir(), "hello")
	initCmd := testbin.Command(bin, "init", "-dir", initDir, "example.com/hello")
	initCmd.Env = env
	if out, err := initCmd.CombinedOutput(); err != nil {
		t.Fatalf("offline gom init: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(initDir, "go.mod")); err != nil {
		t.Fatalf("init go.mod missing: %v", err)
	}
}

// TestRunOutsideModuleLocalDependency: the scratch module is rooted at
// the run package directory. Imports under its fixed module path resolve
// module-local packages just as they do in a real module.
func TestRunOutsideModuleLocalDependency(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	dir := writeFiles(t, map[string]string{
		"m.gom": `package main

import go "fmt"
import "gom.local/scratch/lib"

fn main () -> Unit = {
  ignore (fmt.Println (lib.answer ()))
  ()
}
`,
		"lib/lib.gom": `package lib

fn answer () -> Int = 42
`,
		"lib/lib.gomi": `package lib

fn answer () -> Int
`,
	})

	code, out, errout := invoke("run", filepath.Join(dir, "m.gom"))
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stdout=%q stderr=%q", code, out, errout)
	}
	if out != "42\n" {
		t.Fatalf("stdout = %q", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "lib", "lib.go")); err != nil {
		t.Fatalf("expected generated dependency output: %v", err)
	}
}

// TestInitCreatesTemplates: `gom init` creates a module file carrying the
// requested path and a runnable main.gom template.
func TestInitCreatesTemplates(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{})
	code, out, errout := invoke("init", "-dir", dir, "example.com/hello")
	if code != 0 {
		t.Fatalf("exit = %d; stdout=%q stderr=%q", code, out, errout)
	}
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gomod), "module example.com/hello") {
		t.Fatalf("go.mod = %q", gomod)
	}
	mainGom, err := os.ReadFile(filepath.Join(dir, "main.gom"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainGom), "package main") {
		t.Fatalf("main.gom = %q", mainGom)
	}
}

// TestInitDoesNotOverwrite: existing files are inputs the user may have
// edited. init fills only the missing side and leaves existing bytes alone.
func TestInitDoesNotOverwrite(t *testing.T) {
	t.Parallel()

	sentinel := "package main\n\nfn main () -> Unit = ()\n"
	dir := writeFiles(t, map[string]string{"main.gom": sentinel})
	code, _, errout := invoke("init", "-dir", dir, "example.com/hello")
	if code != 0 {
		t.Fatalf("exit = %d; stderr=%q", code, errout)
	}
	mainGom, err := os.ReadFile(filepath.Join(dir, "main.gom"))
	if err != nil {
		t.Fatal(err)
	}
	if string(mainGom) != sentinel {
		t.Fatalf("main.gom overwritten: %q", mainGom)
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatalf("go.mod not created: %v", err)
	}
}

// TestInitTemplateRuns: the generated pair is not just a textual template —
// it is a runnable project under the current toolchain.
func TestInitTemplateRuns(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()

	haveGo(t)
	dir := writeFiles(t, map[string]string{})
	if code, out, errout := invoke("init", "-dir", dir, "example.com/hello"); code != 0 {
		t.Fatalf("gom init exit = %d; stdout=%q stderr=%q", code, out, errout)
	}
	code, out, errout := invoke("run", filepath.Join(dir, "main.gom"))
	if code != 0 {
		t.Fatalf("gom run exit = %d; stdout=%q stderr=%q", code, out, errout)
	}
	if out != "hello\n" {
		t.Fatalf("stdout = %q", out)
	}
}

// TestInitRejectsEmptyModulePath: an empty explicit module path must not
// produce a malformed module line that blocks later reinitialization.
func TestInitRejectsEmptyModulePath(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{})
	code, _, errout := invoke("init", "-dir", dir, "")
	if code != 2 {
		t.Fatalf("exit = %d, want 2; stderr=%q", code, errout)
	}
	if !strings.Contains(errout, "invalid module path") {
		t.Fatalf("stderr = %q", errout)
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); !os.IsNotExist(err) {
		t.Fatalf("go.mod exists after rejected init: %v", err)
	}
}

// TestInitExistingGoModuleAddsToolchain: initializing inside a pre-existing
// Go project keeps the project module but adds the additive Gom requirement
// the generated template needs to link.
func TestInitExistingGoModuleAddsToolchain(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"go.mod": "module existing.example/project\n\ngo 1.27\n",
	})
	code, _, errout := invoke("init", "-dir", dir, "ignored.example/name")
	if code != 0 {
		t.Fatalf("exit = %d; stderr=%q", code, errout)
	}
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomod)
	if !strings.Contains(text, "module existing.example/project") || !strings.Contains(text, "require github.com/podhmo/gom") {
		t.Fatalf("go.mod = %q", text)
	}
	if strings.Contains(text, "ignored.example") {
		t.Fatalf("explicit module path overwrote existing module: %q", text)
	}
}

// TestInitExistingGoModuleWithReplaceOnly: a replace directive alone is not
// a dependency. init keeps that replace but adds the missing require.
func TestInitExistingGoModuleWithReplaceOnly(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"go.mod": "module existing.example/project\n\ngo 1.27\n\nreplace (\n\t\"github.com/podhmo/gom\" => " + root + "\n)\n",
	})
	code, _, errout := invoke("init", "-dir", dir)
	if code != 0 {
		t.Fatalf("exit = %d; stderr=%q", code, errout)
	}
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomod)
	if !strings.Contains(text, "require github.com/podhmo/gom") || strings.Count(text, "\"github.com/podhmo/gom\" =>") != 1 || strings.Contains(text, "replace github.com/podhmo/gom") {
		t.Fatalf("go.mod = %q", text)
	}
}

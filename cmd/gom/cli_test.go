package main

// Command-level tests: run() is exercised with real files in
// t.TempDir, and TestEndToEnd_BuildAndRun goes all the way through
// the real Go toolchain.

import (
	"encoding/json"
	"fmt"
	"github.com/podhmo/gom/internal/gomimport"
	"github.com/podhmo/gom/internal/testbin"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	// badGom has one resolvable diagnostic: undefined value `y`.
	badGom = `package ex

fn f () -> Int = y
`
	// goodGom compiles cleanly; the Int result lands in the binary.
	goodGom = `package main

type Expr =
  | Num Int
  | Add Expr Expr

fn eval (e: Expr) -> Int =
  match e {
    Num n -> n
    Add l r -> eval l + eval r
  }

fn answer () -> Int =
  eval (Add (Num 40) (Num 2))
`

	// mainGom is a runnable program: `fn main () -> Unit` in
	// `package main` lowers to `func main()`. fmt.Println's real
	// signature is `(int, error)` → Result Int GoError, so the call
	// is discarded under `let _`.
	mainGom = `package main

import go "fmt"

type Expr =
  | Num Int
  | Add Expr Expr

fn eval (e: Expr) -> Int =
  match e {
    Num n -> n
    Add l r -> eval l + eval r
  }

fn main () -> Unit = {
  let _ = fmt.Println("gom answer:", eval (Add (Num 40) (Num 2)))
  ()
}
`
)

// writeFiles creates dir/name for each entry and returns dir.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// invoke runs the CLI and returns (exit code, stdout, stderr).
func invoke(args ...string) (int, string, string) {
	var stdout, stderr strings.Builder
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// jsonLines parses each line of out into a generic object.
func jsonLines(t *testing.T, out string) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for l := range strings.SplitSeq(strings.TrimSpace(out), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("line is not JSON: %q: %v", l, err)
		}
		lines = append(lines, m)
	}
	return lines
}

// lastSummary returns the trailing summary object of a JSON Lines stream.
func lastSummary(t *testing.T, out string) map[string]any {
	t.Helper()
	lines := jsonLines(t, out)
	if len(lines) == 0 {
		t.Fatal("expected at least a summary line")
	}
	sum := lines[len(lines)-1]
	if sum["kind"] != "summary" {
		t.Fatalf("last line kind = %v, want summary: %v", sum["kind"], sum)
	}
	return sum
}

func TestCheckDiagnosticsJSON(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"bad.gom": badGom})
	code, out, errout := invoke("check", filepath.Join(dir, "bad.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 {
		t.Fatalf("got %d stream lines, want 1 diagnostic + 1 summary: %v", len(lines), lines)
	}
	d := lines[0]
	if d["kind"] != "diagnostic" || d["code"] != "E0201" || d["severity"] != "error" {
		t.Errorf("unexpected diagnostic: %v", d)
	}
	if d["message"] != "undefined name `y`" {
		t.Errorf("message = %v", d["message"])
	}
	span, _ := d["span"].(map[string]any)
	start, _ := span["start"].(map[string]any)
	if start["line"] != float64(3) || start["col"] != float64(18) {
		t.Errorf("span.start = %v, want line 3 col 18", start)
	}
	sum := lastSummary(t, out)
	if sum["ok"] != false || sum["errors"] != float64(1) {
		t.Errorf("summary = %v", sum)
	}
	if errout != "" {
		t.Errorf("stderr = %q, want empty", errout)
	}
}

func TestCheckDiagnosticsText(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"bad.gom": badGom})
	code, out, _ := invoke("check", "-format", "text", filepath.Join(dir, "bad.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q", code, out)
	}
	if !strings.Contains(out, "error[E0201]") || !strings.Contains(out, "undefined name `y`") {
		t.Errorf("text output missing diagnostic: %q", out)
	}
}

func TestCheckReportFormatEnvDefaultsToText(t *testing.T) {
	t.Setenv(reportFormatEnv, "text")

	dir := writeFiles(t, map[string]string{"bad.gom": badGom})
	code, out, errout := invoke("check", filepath.Join(dir, "bad.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "error[E0201]") || !strings.Contains(out, "undefined name `y`") {
		t.Errorf("env default did not select text output: %q", out)
	}
	if errout != "" {
		t.Errorf("stderr = %q, want empty", errout)
	}
}

func TestCheckFormatFlagOverridesReportFormatEnv(t *testing.T) {
	t.Setenv(reportFormatEnv, "text")

	dir := writeFiles(t, map[string]string{"bad.gom": badGom})
	code, out, errout := invoke("check", "-format", "json", filepath.Join(dir, "bad.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 || lines[0]["code"] != "E0201" {
		t.Errorf("explicit -format json did not win over env: %v", lines)
	}
}

func TestCheckInvalidReportFormatEnvWarnsAndFallsBack(t *testing.T) {
	t.Setenv(reportFormatEnv, "yaml")

	dir := writeFiles(t, map[string]string{"bad.gom": badGom})
	code, out, errout := invoke("check", filepath.Join(dir, "bad.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 || lines[0]["code"] != "E0201" {
		t.Errorf("invalid env did not fall back to json: %v", lines)
	}
	want := `gom check: warning: invalid GOM_REPORT_FORMAT "yaml" (want json or text); falling back to json`
	if !strings.Contains(errout, want) {
		t.Errorf("stderr = %q, want warning containing %q", errout, want)
	}
}

func TestCheckInvalidReportFormatEnvDoesNotWarnWhenFlagWins(t *testing.T) {
	t.Setenv(reportFormatEnv, "yaml")

	dir := writeFiles(t, map[string]string{"bad.gom": badGom})
	code, out, errout := invoke("check", "-format", "text", filepath.Join(dir, "bad.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "error[E0201]") {
		t.Errorf("explicit -format text did not win over invalid env: %q", out)
	}
	if errout != "" {
		t.Errorf("stderr = %q, want no env warning when -format is explicit", errout)
	}
}

func TestCheckE0201MemberTypoText(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"bad.gom": `package main

fn f (xs: List Int) -> List Int = List.mapp (fn x -> x) xs
`})
	code, out, errout := invoke("check", "-format", "text", filepath.Join(dir, "bad.gom"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "error[E0201]") || !strings.Contains(out, "= note: did you mean `map`?") {
		t.Errorf("text output missing member typo candidate: %q", out)
	}
}

func TestCheckE0201UnimportedStdlibModuleText(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"bad.gom": `package main

fn f () -> Int = list.length [1]
`})
	code, out, errout := invoke("check", "-format", "text", filepath.Join(dir, "bad.gom"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "error[E0201]") || !strings.Contains(out, `= note: add import "list" to use the standard library package`) {
		t.Errorf("text output missing stdlib import guidance: %q", out)
	}
}

func TestCheckE0201BareTypoText(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"bad.gom": `package main

fn f () -> Int = {
  let total = 1
  tota + 1
}
`})
	code, out, errout := invoke("check", "-format", "text", filepath.Join(dir, "bad.gom"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "error[E0201]") || !strings.Contains(out, "= note: did you mean `total`?") {
		t.Errorf("text output missing bare-name typo candidate: %q", out)
	}
}

func TestCheckE0401RecordFieldProvenanceText(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"bad.gom": `package main

type R = { x: Int }

fn bad () -> Unit = {
  let r = { x = "bad" }
  ignore r
  ()
}
`})
	code, out, errout := invoke("check", "-format", "text", filepath.Join(dir, "bad.gom"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "error[E0401]") || !strings.Contains(out, "expected type declared here") {
		t.Errorf("text output missing record field provenance label: %q", out)
	}
}

// Imported .gomi declaration spans are not command inputs, but E0407
// labels them. JSON and text both resolve the dependency file through
// the exact bytes captured while loading it.
func TestCheckE0407ForeignCandidateSource(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"lib/lib.gomi": `package lib

type Point = { x: Float, y: Float }
`,
		"main.gom": `package main

import "example.com/m/lib"

type Point = { x: Float, y: Float }

fn bad () -> Unit = {
  let p = { x = 1.0, y = 2.0 }
  ignore p
  ()
}
`,
	})
	mainPath := filepath.Join(dir, "main.gom")
	gomiPath := filepath.Join(dir, "lib", "lib.gomi")

	code, out, errout := invoke("check", mainPath)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 || lines[0]["code"] != "E0407" {
		t.Fatalf("stream = %v, want one E0407 diagnostic plus summary", lines)
	}
	labels, ok := lines[0]["labels"].([]any)
	if !ok || len(labels) != 2 {
		t.Fatalf("labels = %v, want local and foreign declaration labels", lines[0]["labels"])
	}
	foreign, _ := labels[1].(map[string]any)
	span, _ := foreign["span"].(map[string]any)
	start, _ := span["start"].(map[string]any)
	if span["file"] != gomiPath || start["line"] != float64(3) || start["col"] != float64(1) {
		t.Errorf("foreign label span = %v, want %s:3:1", span, gomiPath)
	}

	code, text, errout := invoke("check", "-format", "text", mainPath)
	if code != 1 {
		t.Fatalf("text exit code = %d, want 1; stdout=%q stderr=%q", code, text, errout)
	}
	if !strings.Contains(text, "--> "+gomiPath+":3:1") ||
		!strings.Contains(text, "type Point = { x: Float, y: Float }") {
		t.Errorf("text output missing foreign declaration snippet: %q", text)
	}
}

// TestCheckE0301TextMissingPatterns runs a real non-exhaustive match
// through the CLI so the text renderer cannot pass only because a unit
// test hand-supplied `missing_patterns`.
func TestCheckE0301TextMissingPatterns(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"match.gom": `package main

type Choice =
  | Yes
  | No

fn pick (x: Choice) -> Int =
  match x {
    Yes -> 1
  }
`})
	code, out, errout := invoke("check", "-format", "text", filepath.Join(dir, "match.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "error[E0301]") ||
		!strings.Contains(out, "patterns not covered:") ||
		!strings.Contains(out, "No") {
		t.Errorf("text output missing real E0301 counterexamples: %q", out)
	}
}

// TestTestClobberGuardTestFile: `gom test` refuses a handwritten
// file sharing the compiler-owned internal test-output name, and the refusal
// advises shim_test.go (shim.go would escape test discovery).
func TestTestClobberGuardTestFile(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"m.gom":               "package main\n\ntest \"ok\" {\n  assert true\n}\n",
		"m__internal_test.go": "// handwritten tests\npackage main\n",
	})
	code, out, _ := invoke("test", filepath.Join(dir, "m.gom"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (E0003 diagnostic); out=%q", code, out)
	}
	if !strings.Contains(out, "E0003") || !strings.Contains(out, "shim_test.go") {
		t.Fatalf("missing refusal or shim_test.go advice: %q", out)
	}
	got, err := os.ReadFile(filepath.Join(dir, "m__internal_test.go"))
	if err != nil || !strings.HasPrefix(string(got), "// handwritten tests") {
		t.Fatalf("handwritten test file changed: %q err=%v", got, err)
	}
}

// TestBuildClobberGuard: a handwritten .go file sharing the
// generated name is never overwritten — `host.gom` emits `host.go`
// beside it, and the guard refuses files without the generated
// marker (wave45 lane D). Regenerating over gom's own output stays
// allowed.
func TestBuildClobberGuard(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"host.gom": "package main\n\nfn main () -> Unit = ()\n",
		"host.go":  "// handwritten helpers\npackage main\n",
	})
	code, out, errout := invoke("build", filepath.Join(dir, "host.gom"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (E0003 diagnostic); stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "refusing to overwrite") || !strings.Contains(out, "E0003") {
		t.Fatalf("missing clobber refusal in the diagnostic stream: %q", out)
	}
	got, err := os.ReadFile(filepath.Join(dir, "host.go"))
	if err != nil || !strings.HasPrefix(string(got), "// handwritten helpers") {
		t.Fatalf("handwritten file changed: %q err=%v", got, err)
	}

	// gom's own output regenerates freely.
	if err := os.WriteFile(filepath.Join(dir, "host.go"),
		[]byte("// Code generated by gom. DO NOT EDIT.\n\npackage main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errout := invoke("build", filepath.Join(dir, "host.gom")); code != 0 {
		t.Fatalf("regenerating over marked output failed: code=%d stderr=%q", code, errout)
	}
}

// TestCheckExternBinding covers CLI-E0509 (implementation-gaps):
// `gom check`/`build` route through the gomimport composite, which
// forwards check.ExternSource to the Go loader — an extern entry
// that drifts from the raw Go signature reports E0509 at the CLI
// exactly like the snippet/library paths do.
func TestCheckExternBinding(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"m.gom": `package main

import go "os"

extern go "os" {
  fn Remove (name: String) (n: Int) -> Result Unit GoError
}
`})
	code, out, errout := invoke("check", "-format", "text", filepath.Join(dir, "m.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "error[E0509]") ||
		!strings.Contains(out, "declares 2 parameter(s)") {
		t.Errorf("text output missing E0509 binding diagnostic: %q", out)
	}
}

func TestExternBackingWitness(t *testing.T) {
	haveGo(t)

	src := `package main

@extern
fn unused (x: Int) -> Int

@extern
fn choose (x: a) (y: a) -> a

@extern let version : String

fn main () -> Unit = ()
`
	correct := `package main

func unused(x int64) int64 { return x }
func choose[A any](x, y A) A { return x }
var version string
`
	drift := `package main

func unused(x string) int64 { return 0 }
func choose[A any](x, y A) A { return x }
var version int
`
	for _, tt := range []struct {
		name    string
		shim    string
		want    int
		outs    []string
		notouts []string
	}{
		{name: "missing unused backing", want: 1, outs: []string{"undefined: unused", "undefined: version", "x.gom"}},
		{name: "correct backing", shim: correct, want: 0},
		{name: "signature drift", shim: drift, want: 1, outs: []string{"cannot use unused", "cannot use version", "x.gom"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"x.gom": src}
			if tt.shim != "" {
				files["shim.go"] = tt.shim
			}
			dir := writeFiles(t, files)
			testModule(t, dir)
			code, out, errout := invoke("test", filepath.Join(dir, "x.gom"))
			if code != tt.want {
				t.Fatalf("exit code = %d, want %d; stdout=%q stderr=%q", code, tt.want, out, errout)
			}
			for _, want := range tt.outs {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q: %q", want, out)
				}
			}
		})
	}
}

func TestCheckClean(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"a.gom": goodGom})
	code, out, _ := invoke("check", filepath.Join(dir, "a.gom"))

	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q", code, out)
	}
	lines := jsonLines(t, out)
	if len(lines) != 1 || lines[0]["kind"] != "summary" {
		t.Fatalf("want only a summary line, got %v", lines)
	}
	if lastSummary(t, out)["ok"] != true {
		t.Errorf("summary.ok = %v", lastSummary(t, out)["ok"])
	}
}

func TestCheckDirectory(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"pkg/a.gom":    "package pkg\n\nfn a () -> Int = 1\n",
		"pkg/b.gom":    "package pkg\n\nfn b () -> Int = nope\n",
		"pkg/pkg.gomi": "package pkg\n\nfn a () -> Int\nfn b () -> Int\n",
	})
	code, out, _ := invoke("check", filepath.Join(dir, "pkg"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q", code, out)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 { // b.gom's E0201 + summary
		t.Fatalf("got %d lines: %v", len(lines), lines)
	}
	span, _ := lines[0]["span"].(map[string]any)
	if !strings.HasSuffix(span["file"].(string), "b.gom") {
		t.Errorf("diagnostic file = %v, want b.gom", span["file"])
	}
	sum := lastSummary(t, out)
	files, _ := sum["files"].([]any)
	if len(files) != 3 { // a.gom + b.gom + i.gomi all processed
		t.Errorf("summary.files = %v, want 3 entries", files)
	}
}

func TestCheckInterfaceFile(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"i.gomi": "package shapes\n\ntype Shape\nfn area (s: Shape) -> Float\n",
	})
	code, out, errout := invoke("check", filepath.Join(dir, "i.gomi"))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q stderr=%q", code, out, errout)
	}
	if lastSummary(t, out)["ok"] != true {
		t.Errorf("summary = %v", lastSummary(t, out))
	}
}

func TestModuleOfAcceptsTrailingComment(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"go.mod": "module m// trailing comment\n\ngo 1.27\n",
	})
	mp, md, ok := moduleOf(dir)
	if !ok || mp != "m" || md != dir {
		t.Fatalf("moduleOf = (%q, %q, %v), want (m, %q, true)", mp, md, ok, dir)
	}
}

func TestExpandModuleLocalDepsTransitivelyAddsPackageFiles(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"main.gom": `package main

import "m/a"

fn main () -> Unit = ()
`,
		"a/a.gom": `package a

import "m/b"

fn f () -> Int = b.g ()
`,
		"a/x.gom": `package x

fn h () -> Int = 2
`,
		"b/b.gom": `package b

fn g () -> Int = 1
`,
	})
	testModule(t, dir)
	explicit, err := readInputs([]string{filepath.Join(dir, "main.gom")})
	if err != nil {
		t.Fatal(err)
	}
	got, err := expandModuleLocalDeps(explicit)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		filepath.Join(dir, "main.gom"):   false,
		filepath.Join(dir, "a", "a.gom"): true,
		filepath.Join(dir, "a", "x.gom"): true,
		filepath.Join(dir, "b", "b.gom"): true,
	}
	if len(got) != len(want) {
		t.Fatalf("expanded %d inputs, want %d: %#v", len(got), len(want), got)
	}
	for _, in := range got {
		auto, ok := want[in.path]
		if !ok {
			t.Fatalf("unexpected input %s", in.path)
		}
		if in.auto != auto {
			t.Fatalf("%s auto = %v, want %v", in.path, in.auto, auto)
		}
	}
}

func TestExpandModuleLocalDepsSkipsToolchainStdlib(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"main.gom": `package main

import "list"

fn main () -> Unit = ()
`,
		"stdlib/list/list.gom": `package list

fn f () -> Int = 1
`,
	})
	testModule(t, dir)
	gomod := "module github.com/podhmo/gom\n\ngo 1.27\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	explicit, err := readInputs([]string{filepath.Join(dir, "main.gom")})
	if err != nil {
		t.Fatal(err)
	}
	got, err := expandModuleLocalDeps(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expanded %d inputs, want only the explicit input: %#v", len(got), got)
	}
}

func TestExpandModuleLocalDepsSkipsSymlinkedExternalModule(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"main.gom": `package main

import "m/dep"

fn main () -> Unit = ()
`,
	})
	testModule(t, dir)
	external := t.TempDir()
	if err := os.WriteFile(filepath.Join(external, "go.mod"), []byte("module example.com/external\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(external, "dep.gom"), []byte("package dep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(dir, "dep")); err != nil {
		t.Fatal(err)
	}
	explicit, err := readInputs([]string{filepath.Join(dir, "main.gom")})
	if err != nil {
		t.Fatal(err)
	}
	got, err := expandModuleLocalDeps(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expanded %d inputs, want only the explicit input: %#v", len(got), got)
	}
}

func TestExpandModuleLocalDepsThroughCheckoutSymlink(t *testing.T) {
	t.Parallel()

	real := writeFiles(t, map[string]string{
		"main.gom": `package main

import "m/dep"

fn main () -> Unit = ()
`,
		"dep/dep.gom": "package dep\n\nfn f () -> Int = 1\n",
		"dep/x.gom":   "package x\n\nfn omitted () -> Int = 1\n",
	})
	testModule(t, real)
	link := filepath.Join(t.TempDir(), "checkout")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	explicit, err := readInputs([]string{filepath.Join(link, "main.gom"), filepath.Join(real, "dep", "dep.gom")})
	if err != nil {
		t.Fatal(err)
	}
	got, err := expandModuleLocalDeps(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expanded %d inputs through checkout symlink, want 2: %#v", len(got), got)
	}
}

func TestExpandModuleLocalDepsKeepsFileSymlinksInSeparatePackages(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"main.gom": `package main

import "m/a"
import "m/b"

fn main () -> Unit = ()
`,
		"shared.gom": "package shared\n\nfn f () -> Int = 1\n",
	})
	testModule(t, dir)
	for _, pkg := range []string{"a", "b"} {
		if err := os.MkdirAll(filepath.Join(dir, pkg), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(dir, "shared.gom"), filepath.Join(dir, pkg, pkg+".gom")); err != nil {
			t.Fatal(err)
		}
	}
	explicit, err := readInputs([]string{filepath.Join(dir, "main.gom")})
	if err != nil {
		t.Fatal(err)
	}
	got, err := expandModuleLocalDeps(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("expanded %d inputs, want main plus both package-local symlink entries: %#v", len(got), got)
	}
}

func TestBuildModuleLocalDependencyKeepsOutputBesideSource(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"main.gom":     "package main\n\nimport \"m/dep\"\n\nfn main () -> Unit = {\n  let _ = dep.one ()\n  ()\n}\n",
		"dep/dep.gom":  "package dep\n\nfn one () -> Int = 1\n",
		"dep/dep.gomi": "package dep\n\nfn one () -> Int\n",
	})
	testModule(t, dir)
	out := filepath.Join(dir, "dist", "main.go")

	code, stdout, stderr := invoke("build", "-o", out, filepath.Join(dir, "main.gom"))
	if code != 0 {
		t.Fatalf("gom build: exit %d; stdout=%q stderr=%q", code, stdout, stderr)
	}
	for _, p := range []string{out, filepath.Join(dir, "dep", "dep.go")} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected output %s: %v", p, err)
		}
	}
}

func TestBuildRejectsSymlinkedOutputCollision(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"main.gom":     "package main\n\nimport \"m/dep\"\n\nfn main () -> Unit = {\n  let _ = dep.one ()\n  ()\n}\n",
		"dep/dep.gom":  "package dep\n\nfn one () -> Int = 1\n",
		"dep/dep.gomi": "package dep\n\nfn one () -> Int\n",
	})
	testModule(t, dir)
	target := filepath.Join(dir, "dep", "dep.go")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "out.go")
	if err := os.Symlink(target, alias); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := invoke("build", "-o", alias, filepath.Join(dir, "main.gom"))
	if code != 2 || !strings.Contains(stderr, "assigned to both") {
		t.Fatalf("gom build: exit %d, want collision rejection; stderr=%q", code, stderr)
	}
	if b, err := os.ReadFile(target); err != nil || string(b) != "old" {
		t.Fatalf("collision target changed: %q, %v", b, err)
	}
}

func TestBuildRejectsDanglingSymlinkOutputCollision(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"main.gom":     "package main\n\nimport \"m/dep\"\n\nfn main () -> Unit = {\n  let _ = dep.one ()\n  ()\n}\n",
		"dep/dep.gom":  "package dep\n\nfn one () -> Int = 1\n",
		"dep/dep.gomi": "package dep\n\nfn one () -> Int\n",
	})
	testModule(t, dir)
	alias := filepath.Join(dir, "out.go")
	if err := os.Symlink(filepath.Join(dir, "dep", "dep.go"), alias); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := invoke("build", "-o", alias, filepath.Join(dir, "main.gom"))
	if code != 2 || !strings.Contains(stderr, "assigned to both") {
		t.Fatalf("gom build: exit %d, want collision rejection; stderr=%q", code, stderr)
	}
}

func TestBuildRejectsOutputCollisionWithAutoDependency(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"main.gom": `package main

import "m/dep"

fn main () -> Unit = {
  let _ = dep.one ()
  ()
}
`,
		"dep/dep.gom": `package dep

fn one () -> Int = 1
`,
		"dep/dep.gomi": `package dep

fn one () -> Int
`,
	})
	testModule(t, dir)
	collision := filepath.Join(dir, "dep", "dep.go")

	code, stdout, stderr := invoke("build", "-o", collision, filepath.Join(dir, "main.gom"))
	if code != 2 {
		t.Fatalf("gom build: exit %d, want 2; stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "assigned to both") {
		t.Fatalf("stderr = %q, want collision explanation", stderr)
	}
	if _, err := os.Stat(collision); !os.IsNotExist(err) {
		t.Fatalf("collision output exists after rejection: stat err=%v", err)
	}
}

func TestBuildWritesGo(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"m.gom": goodGom})
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	code, out, _ := invoke("build", "-o", outDir, filepath.Join(dir, "m.gom"))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q", code, out)
	}
	gen := filepath.Join(outDir, "m.go")
	src, err := os.ReadFile(gen)
	if err != nil {
		t.Fatalf("generated file missing: %v", err)
	}
	if !strings.Contains(string(src), "package main") || !strings.Contains(string(src), "func answer") {
		t.Errorf("generated source unexpected: %s", src)
	}
	sum := lastSummary(t, out)
	outputs, _ := sum["outputs"].([]any)
	if len(outputs) != 1 || outputs[0] != gen {
		t.Errorf("summary.outputs = %v, want [%s]", outputs, gen)
	}
}

// TestBuildVerbatimDupCrossFile drives the collision through the
// CLI on a two-file package: Foo_Bar and FooBar claim the same Go
// name in different members, so the command exits nonzero, reports
// E0608, and writes no .go file at all (the package is atomic).
func TestBuildVerbatimDupCrossFile(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"pkg/pkg.gomi": "package pkg\n\ntype Foo_Bar = { x: Int }\ntype FooBar = { y: Int }\n",
		"pkg/a.gom":    "package pkg\n\ntype Foo_Bar = { x: Int }\n",
		"pkg/b.gom":    "package pkg\n\ntype FooBar = { y: Int }\n",
	})
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	code, out, _ := invoke("build", "-o", outDir, filepath.Join(dir, "pkg"))
	if code == 0 {
		t.Fatalf("exit code = 0, want failure; stdout=%q", out)
	}
	var e0608 bool
	for _, l := range jsonLines(t, out) {
		if l["code"] == "E0608" {
			e0608 = true
		}
	}
	if !e0608 {
		t.Errorf("no E0608 diagnostic in output: %q", out)
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".go") {
			t.Errorf("withheld package still wrote %s", e.Name())
		}
	}
}

// TestBuildSkipsTestCode is the spec 11.6 regression: `gom build`
// type- and pattern-checks `test` blocks (and the assert/assert_eq
// builtins inside them) but emits no test code — no lowering E0901,
// no _test.go output.
func TestBuildSkipsTestCode(t *testing.T) {
	t.Parallel()

	src := `package m

@test
fn helper (x: Int) -> Int = x + 1

fn main () -> Unit = ()

test "arith" {
  assert_eq (helper 1) 2
  assert ((1 + 1) == 2)
}
`
	dir := writeFiles(t, map[string]string{
		"m.gom":  src,
		"m.gomi": "package m\n\nfn main () -> Unit\n",
	})
	code, out, _ := invoke("build", filepath.Join(dir, "m.gom"))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "m.go")); err != nil {
		t.Errorf("m.go not written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "m__internal_test.go")); !os.IsNotExist(err) {
		t.Errorf("m__internal_test.go was written under gom build: %v", err)
	}
	gen, err := os.ReadFile(filepath.Join(dir, "m.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"TestArith", "helper", "AssertEq"} {
		if strings.Contains(string(gen), s) {
			t.Errorf("generated source contains test code %q:\n%s", s, gen)
		}
	}
}

// TestBuildSelfImportPath is the stdlib-layout self-import
// regression (docs/problems/
// 2026-11-05-self-import-path-layout-convention.md): SelfImportPath
// is the input directory's module-relative import path, decided by
// the nearest go.mod — not a lexical `stdlib/<pkg>` scan of the
// input's spelling. The toolchain's own stdlib/list builds with
// unqualified self-references (a `gom build` run inside that
// directory with a basename input used to emit a self-import that
// only `go build` would reject), while a foreign module reusing
// the stdlib/<pkg> layout keeps the real toolchain import.
func TestBuildSelfImportPath(t *testing.T) {
	t.Parallel()

	// The toolchain side: building the real stdlib/list must not
	// self-import — references into its own package emit bare
	// identifiers regardless of how the input path is spelled.
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "stdlib", "list", "list.gom")
	out := filepath.Join(t.TempDir(), "list.go")
	code, stdout, _ := invoke("build", "-o", out, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q", code, stdout)
	}
	gen, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	body := string(gen)
	if strings.Contains(body, `"github.com/podhmo/gom/stdlib/list"`) {
		t.Errorf("toolchain stdlib source self-imports its own package:\n%s", body)
	}
	if !strings.Contains(body, "func Of[A any](x A) List[A]") {
		t.Errorf("want unqualified self-references (func Of[A any](x A) List[A]):\n%s", body)
	}
	if !strings.Contains(body, `"github.com/podhmo/gom/stdlib/option"`) {
		t.Errorf("sibling toolchain import went missing:\n%s", body)
	}

	// The user side: a foreign module reusing the stdlib/<pkg>
	// layout is not the toolchain package — the generated file must
	// import the real toolchain stdlib, not emit bare references.
	dir := writeFiles(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		filepath.Join("stdlib", "list", "main.gom"): `package main

fn main () -> Unit = {
  ignore (List.length (List.of 3))
}
`,
	})
	upath := filepath.Join(dir, "stdlib", "list", "main.gom")
	code, stdout, _ = invoke("build", upath)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q", code, stdout)
	}
	ugen, err := os.ReadFile(filepath.Join(dir, "stdlib", "list", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	ubody := string(ugen)
	if !strings.Contains(ubody, `"github.com/podhmo/gom/stdlib/list"`) {
		t.Errorf("user-layout package dropped the real toolchain import:\n%s", ubody)
	}
	if !strings.Contains(ubody, "list.Of[int64](") || !strings.Contains(ubody, "list.Length[int64](") {
		t.Errorf("want qualified toolchain references (list.Of/list.Length):\n%s", ubody)
	}
}

// TestBuildEqBudgetTerminates is the mint-budget regression:
// `type W a = {next: List (W (W a))}` is a self-application whose
// expansion grows at every level — `x == y` on it used to mint
// comparators forever (gom check passed; gom build hung). The
// eqDeclLimit cap must answer E0906 inside the timeout instead.
func TestBuildEqBudgetTerminates(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"w.gom": `package ex

type W a = {next: List (W (W a))}

fn eq (x: W Int) (y: W Int) -> Bool = x == y
`})
	type result struct {
		code int
		out  string
	}
	done := make(chan result, 1)
	go func() {
		code, out, _ := invoke("build", filepath.Join(dir, "w.gom"))
		done <- result{code, out}
	}()
	select {
	case r := <-done:
		if r.code != 1 {
			t.Fatalf("exit code = %d, want 1 (diagnostic); out=%q", r.code, r.out)
		}
		if !strings.Contains(r.out, `"E0906"`) {
			t.Fatalf("output lacks E0906: %q", r.out)
		}
	case <-time.After(90 * time.Second):
		t.Fatal("gom build did not return within 90s — comparator minting diverged")
	}
}

func TestBuildDefaultOutputBesideInput(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"m.gom":  "package m\n\nfn f () -> Int = 1\n",
		"m.gomi": "package m\n\nfn f () -> Int\n",
	})
	code, _, _ := invoke("build", filepath.Join(dir, "m.gom"))
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "m.go")); err != nil {
		t.Errorf("m.go not written beside m.gom: %v", err)
	}
}

func TestBuildDoesNotWriteOnErrors(t *testing.T) {
	t.Parallel()

	// Two separate packages (different directories): a failure in
	// one does not stop the clean package's output. (The clean
	// package is `package main` — a program root has no .gomi
	// contract to fail.)
	dir := writeFiles(t, map[string]string{
		"bad/bad.gom":   badGom,
		"good/good.gom": "package main\n\nfn f () -> Int = 1\n",
	})
	code, out, _ := invoke("build", filepath.Join(dir, "bad", "bad.gom"), filepath.Join(dir, "good", "good.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "bad", "bad.go")); !os.IsNotExist(err) {
		t.Errorf("bad.go was written despite diagnostics: %v", err)
	}
	// The clean package still produces output.
	if _, err := os.Stat(filepath.Join(dir, "good", "good.go")); err != nil {
		t.Errorf("good.go missing: %v", err)
	}
	sum := lastSummary(t, out)
	outputs, _ := sum["outputs"].([]any)
	if len(outputs) != 1 {
		t.Errorf("summary.outputs = %v, want 1 entry", outputs)
	}
}

func TestBuildDoesNotWritePartialPackage(t *testing.T) {
	t.Parallel()

	// Files in one directory form one package: a diagnostic in any
	// member blocks every output of the package — emitting a partial
	// package would leave a directory whose generated files may not
	// even reference each other consistently.
	dir := writeFiles(t, map[string]string{
		"bad.gom":  "package m\n\nfn f () -> Int = y\n",
		"good.gom": "package m\n\nfn g () -> Int = 1\n",
	})
	code, out, _ := invoke("build", filepath.Join(dir, "bad.gom"), filepath.Join(dir, "good.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	for _, name := range []string{"bad.go", "good.go"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s was written despite a package member failing: %v", name, err)
		}
	}
	sum := lastSummary(t, out)
	outputs, _ := sum["outputs"].([]any)
	if len(outputs) != 0 {
		t.Errorf("summary.outputs = %v, want no entries", outputs)
	}
}

func TestBuildWithholdsOnInterfaceFailure(t *testing.T) {
	t.Parallel()

	// The .gomi conformance pass runs after codegen, so its E0601 /
	// E0603 arrive when the .go is ready to write — a package whose
	// contract failed still writes nothing.
	dir := writeFiles(t, map[string]string{
		// E0601: a library package with no .gomi at all.
		"noiface/lib.gom": "package lib\n\nfn f () -> Int = 1\n",
		// E0603: implementation drifts from the interface.
		"mismatch/mism.gom":  "package mism\n\nfn f () -> Int = 1\n",
		"mismatch/mism.gomi": "package mism\n\nfn f () -> String\n",
		// A clean main package beside them still writes — the
		// failures are package-scoped, not run-scoped.
		"app/main.gom": "package main\n\nfn f () -> Int = 1\n",
	})
	code, out, _ := invoke("build",
		filepath.Join(dir, "noiface", "lib.gom"),
		filepath.Join(dir, "mismatch", "mism.gom"),
		filepath.Join(dir, "app", "main.gom"))

	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	for _, rel := range []string{"noiface/lib.go", "mismatch/mism.go"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); !os.IsNotExist(err) {
			t.Errorf("%s was written despite interface failure: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "app", "main.go")); err != nil {
		t.Errorf("main.go missing — the clean package should still write: %v", err)
	}
	sum := lastSummary(t, out)
	outputs, _ := sum["outputs"].([]any)
	if len(outputs) != 1 {
		t.Errorf("summary.outputs = %v, want 1 entry (the clean package)", outputs)
	}
}

func TestCheckRejectsNonGomFile(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"note.txt": "not gom\n"})
	code, _, errout := invoke("check", filepath.Join(dir, "note.txt"))
	if code != 2 || !strings.Contains(errout, "not a .gom source file") {
		t.Errorf("exit = %d stderr = %q; want 2 and a not-a-.gom error", code, errout)
	}
}

func TestBuildRejectsInterfaceFile(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"i.gomi": "package p\n\nfn f (x: Int) -> Int\n"})
	code, _, errout := invoke("build", filepath.Join(dir, "i.gomi"))
	if code != 2 || !strings.Contains(errout, "interface file") {
		t.Errorf("exit = %d stderr = %q; want 2 and an interface-file error", code, errout)
	}
}

func TestBuildOutFileRequiresSingleInput(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"a.gom": "package m\n\nfn a () -> Int = 1\n",
		"b.gom": "package m\n\nfn b () -> Int = 2\n",
	})
	code, _, errout := invoke("build",
		"-o", filepath.Join(dir, "x.go"),
		filepath.Join(dir, "a.gom"), filepath.Join(dir, "b.gom"))
	if code != 2 || !strings.Contains(errout, "single input") {
		t.Errorf("exit = %d stderr = %q; want 2 and a single-input error", code, errout)
	}
}

func TestBuildUnknownFormat(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"a.gom": "package m\n\nfn a () -> Int = 1\n"})
	code, _, errout := invoke("build", "-format", "xml", filepath.Join(dir, "a.gom"))
	if code != 2 || !strings.Contains(errout, "unknown -format") {
		t.Errorf("exit = %d stderr = %q; want 2 and unknown-format error", code, errout)
	}
}

func TestDumpPhases(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"a.gom": goodGom})
	f := filepath.Join(dir, "a.gom")

	for phase, want := range map[string]string{
		"syntax":  "(file@",         // sexp over the surface AST
		"resolve": "(resolved",      // resolved wrapper node
		"check":   ":(Unit -> Int)", // typed signatures annotate nodes
		"core":    "(dswitch",       // decision tree, only in core
	} {
		code, out, _ := invoke("dump", "-phase", phase, f)
		if code != 0 {
			t.Errorf("dump -phase=%s: exit %d, want 0", phase, code)
			continue
		}
		if !strings.Contains(out, want) {
			t.Errorf("dump -phase=%s: stdout missing %q: %q", phase, want, out)
		}
	}

	// On a bad input the dump stops at the failing phase's boundary:
	// diagnostics go to stderr, stdout stays empty, exit is 1.
	badDir := writeFiles(t, map[string]string{"bad.gom": badGom})
	code, out, errout := invoke("dump", "-phase", "core", filepath.Join(badDir, "bad.gom"))
	if code != 1 {
		t.Errorf("dump on bad input: exit %d, want 1", code)
	}
	if out != "" {
		t.Errorf("dump on bad input: stdout = %q, want empty (no core)", out)
	}
	if !strings.Contains(errout, "E0201") {
		t.Errorf("dump on bad input: stderr missing diagnostic: %q", errout)
	}
	if _, _, e := invoke("dump", "-phase", "bogus", f); !strings.Contains(e, "unknown phase") {
		t.Errorf("unknown phase: stderr = %q", e)
	}

	// A .gomi reaches check but has bodiless fns — dump -phase=check
	// must not panic on the nil Body (regression: treedump.texpr used
	// to hit panic("unreachable") on it).
	gomiDir := writeFiles(t, map[string]string{"sig.gomi": "package p\n\nfn f (x: Int) -> Int\n"})
	code, out, _ = invoke("dump", "-phase", "check", filepath.Join(gomiDir, "sig.gomi"))
	if code != 0 {
		t.Errorf("dump -phase=check on .gomi: exit %d, want 0", code)
	}
	if !strings.Contains(out, "(?)") {
		t.Errorf("dump -phase=check on .gomi: stdout missing nil-body marker: %q", out)
	}
}

func TestDumpMultifilePackage(t *testing.T) {
	t.Parallel()

	// A .gom file shares its package scope with siblings: dumping one
	// file of a multi-file package must not misreport its references
	// to sibling declarations as E0201 — the dump compiles the
	// directory's unit, like `gom build <dir>` would.
	dir := writeFiles(t, map[string]string{
		"a.gom": "package ex\n\nfn use () -> Int = helper 1\n",
		"b.gom": "package ex\n\nfn helper (n: Int) -> Int = n + 1\n",
	})
	code, out, errout := invoke("dump", "-phase", "check", filepath.Join(dir, "a.gom"))
	if code != 0 {
		t.Fatalf("dump -phase=check: exit %d, want 0; stderr=%q", code, errout)
	}
	if strings.Contains(errout, "E0201") {
		t.Errorf("sibling declaration misreported as undefined: %q", errout)
	}
	if !strings.Contains(out, "helper") {
		t.Errorf("dump output missing the sibling reference: %q", out)
	}
}

// TestEndToEnd_BuildAndRun is the full proof: gom build emits .go —
// `fn main () -> Unit` in `package main` becomes Go's `func main()`
// (core.FuncDecl.IsEntry) — the real Go toolchain compiles the module
// with no hand-written shim, and the binary runs and prints the
// answer.
func TestEndToEnd_BuildAndRun(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: %.2fs on last run, skipping in short mode", 1.99)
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
	dir := writeFiles(t, map[string]string{"prog.gom": mainGom})
	outDir := filepath.Join(dir, "mod")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	code, out, errout := invoke("build", "-o", outDir, filepath.Join(dir, "prog.gom"))
	if code != 0 {
		t.Fatalf("gom build: exit %d; stdout=%q stderr=%q", code, out, errout)
	}

	// The generated file carries the whole program — the module only
	// needs a go.mod pointing at the gom module (rt/stdlib) via this
	// worktree.
	gomod := "module e2e\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	if err := os.WriteFile(filepath.Join(outDir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(outDir, "prog")
	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")
	buildCmd := testbin.GoCommand(t, gobin, outDir, env, ".", "build", "-o", bin, ".")
	if b, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	runCmd := testbin.Command(bin)
	if b, err := runCmd.CombinedOutput(); err != nil {
		t.Fatalf("running binary: %v\n%s", err, b)
	} else if !strings.Contains(string(b), "gom answer: 42") {
		t.Fatalf("binary output %q, want %q", b, "gom answer: 42")
	}
}

// TestEndToEnd_PanicPolicyReportsBeforeCrash runs a generated program
// whose Task dies after installing Panic.install. The observer output
// must precede the process panic, and both spawn and crash frames must
// use .gom positions through the generated //line directives.
func TestEndToEnd_PanicPolicyReportsBeforeCrash(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: %.2fs on last run, skipping in short mode", 1.99)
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
	src := `package main

import go "fmt"

fn main () -> Unit = {
  Panic.install (fn report -> {
    let (_, message, _, _, _, spawn) = report
    ignore (fmt.Println message)
    ignore (fmt.Println spawn)
  })
  let x = 0
  let t = Task.spawn (fn () -> 1 / x)
  ignore (Task.await t)
}
`
	dir := writeFiles(t, map[string]string{"panic_policy.gom": src})
	outDir := filepath.Join(dir, "mod")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("build", "-o", outDir, filepath.Join(dir, "panic_policy.gom"))
	if code != 0 {
		t.Fatalf("gom build: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	gomod := "module panicpolicy\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	if err := os.WriteFile(filepath.Join(outDir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(outDir, "panic_policy")
	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")
	buildCmd := testbin.GoCommand(t, gobin, outDir, env, ".", "build", "-o", bin, ".")
	if b, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	runCmd := testbin.Command(bin)
	b, err := runCmd.CombinedOutput()
	if err == nil {
		t.Fatalf("binary unexpectedly succeeded:\n%s", b)
	}
	got := string(b)
	report := strings.Index(got, "runtime error: integer divide by zero\n")
	spawn := strings.Index(got, "panic_policy.gom:12")
	crash := strings.Index(got, "panic: runtime error: integer divide by zero")
	frame := strings.Index(got, "panic_policy.gom:13")
	if report < 0 || spawn < 0 || crash < 0 || frame < 0 {
		t.Fatalf("output missing report/spawn/crash/.gom frame (report=%d spawn=%d crash=%d frame=%d):\n%s", report, spawn, crash, frame, got)
	}
	if report > crash || spawn > crash {
		t.Fatalf("observer output was not before crash (report=%d spawn=%d crash=%d):\n%s", report, spawn, crash, got)
	}
}

// messyGom is deliberately unformatted: irregular spacing and no
// blank line after the package clause.
const messyGom = `package main
fn  f (x:Int) ->Int=x
`

// TestFmtStdout formats one file to stdout: the formatted source is
// the whole stdout — the summary goes to stderr so
// `gom fmt a.gom > a.gom` is safe.
func TestFmtStdout(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"m.gom": messyGom})
	code, out, errout := invoke("fmt", filepath.Join(dir, "m.gom"))
	if code != 0 {
		t.Fatalf("gom fmt: exit %d; stderr=%q", code, errout)
	}
	if out != "package main\n\nfn f (x: Int) -> Int = x\n" {
		t.Errorf("stdout is not exactly the formatted source: %q", out)
	}
	if sum := lastSummary(t, errout); sum["ok"] != true {
		t.Errorf("stderr summary not ok: %v", sum)
	}
}

// TestFmtWrite rewrites a dirty file in place and lists it in the
// summary's outputs; a second run finds nothing to do.
func TestFmtWrite(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"m.gom": messyGom})
	p := filepath.Join(dir, "m.gom")
	code, out, errout := invoke("fmt", "-w", p)
	if code != 0 {
		t.Fatalf("gom fmt -w: exit %d; stderr=%q", code, errout)
	}
	if out != "" {
		t.Errorf("gom fmt -w: stdout = %q, want empty", out)
	}
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "fn f (x: Int) -> Int = x") {
		t.Fatalf("file not formatted: %q", got)
	}
	if sum := lastSummary(t, errout); sum["ok"] != true {
		t.Errorf("summary not ok: %v", sum)
	}
	code, _, errout = invoke("fmt", "-w", p)
	if code != 0 {
		t.Fatalf("second gom fmt -w: exit %d", code)
	}
	if sum := lastSummary(t, errout); len(sum["outputs"].([]any)) != 0 {
		t.Errorf("second run should report no outputs: %v", sum)
	}
}

// TestFmtListDiffCheck covers the reporting modes: -l prints the
// path, -d prints a diff, --check fails on dirty files.
func TestFmtListDiffCheck(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"m.gom": messyGom})
	p := filepath.Join(dir, "m.gom")

	// -l prints exactly the path list — the message stream stays on
	// stderr so the list pipes into xargs.
	code, out, _ := invoke("fmt", "-l", p)
	if code != 0 || out != p+"\n" {
		t.Errorf("gom fmt -l: exit %d, stdout %q; want 0 and just the path", code, out)
	}
	code, out, _ = invoke("fmt", "-d", p)
	if code != 0 || !strings.Contains(out, "-fn  f (x:Int) ->Int=x") {
		t.Errorf("gom fmt -d: exit %d, stdout %q; want a - line", code, out)
	}
	if strings.Contains(out, `"kind"`) {
		t.Errorf("gom fmt -d: stdout carries message-stream JSON: %q", out)
	}
	// --check: stdout stays empty; the unformatted messages and the
	// summary go to stderr.
	code, out, errout := invoke("fmt", "--check", p)
	if code != 1 {
		t.Errorf("gom fmt --check: exit %d; want 1 for a dirty file", code)
	}
	if out != "" {
		t.Errorf("gom fmt --check: stdout = %q, want empty", out)
	}
	if !strings.Contains(errout, "unformatted") {
		t.Errorf("gom fmt --check: stderr missing unformatted message: %q", errout)
	}
	// The summary's ok tracks error diagnostics (none here); the
	// dirty signal is the unformatted messages plus exit code 1.
	if sum := lastSummary(t, errout); sum["ok"] != true {
		t.Errorf("gom fmt --check: stderr summary = %v", sum)
	}
	if code, _, _ := invoke("fmt", "-w", p); code != 0 {
		t.Fatalf("gom fmt -w: exit %d", code)
	}
	code, out, _ = invoke("fmt", "-l", p)
	if code != 0 || out != "" {
		t.Errorf("gom fmt -l after -w: exit %d, stdout %q; want clean", code, out)
	}
	code, _, _ = invoke("fmt", "--check", p)
	if code != 0 {
		t.Errorf("gom fmt --check after -w: exit %d; want 0", code)
	}
}

// TestFmtStdin feeds "-" a source on stdin and gets the formatted
// text on stdout, the message stream on stderr.
func TestFmtStdin(t *testing.T) {
	// os.Stdin is process-global; keep this test out of the parallel pool.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = old }()
	go func() {
		w.WriteString(messyGom)
		w.Close()
	}()
	var stdout, stderr strings.Builder
	code := run([]string{"fmt", "-"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("gom fmt -: exit %d; stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "fn f (x: Int) -> Int = x") {
		t.Errorf("stdout missing formatted source: %q", stdout.String())
	}
}

// TestFmtParseError reports diagnostics and exits 1 without writing
// anything for an unparseable file.
func TestFmtParseError(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"bad.gom": "package main\n\nfn = (\n"})
	p := filepath.Join(dir, "bad.gom")
	code, out, errout := invoke("fmt", "-w", p)
	if code != 1 {
		t.Errorf("gom fmt -w on syntax error: exit %d; want 1", code)
	}
	got, _ := os.ReadFile(p)
	if string(got) != "package main\n\nfn = (\n" {
		t.Errorf("errored file was modified: %q", got)
	}
	if out != "" {
		t.Errorf("errored run wrote to stdout: %q", out)
	}
	if sum := lastSummary(t, errout); sum["ok"] != false {
		t.Errorf("summary should not be ok: %v", sum)
	}
}

// strconvGom is the canonical P1 program (P1-13, the shape the V-1
// tutorial builds on): `import go "strconv"`, `|?> sequencing of
// Result-returning Go calls, and a match on the Result.
const strconvGom = `package main

import go "fmt"
import go "strconv"

fn parse_sum (a: String) (b: String) -> Result Int GoError =
  strconv.Atoi a
  |?> fn x -> strconv.Atoi b
  |?> fn y -> Ok (x + y)

fn main () -> Unit = {
  match parse_sum "40" "2" {
    Ok n -> { let _ = fmt.Println(strconv.Itoa(n)); () }
    Err _ -> { let _ = fmt.Println("parse failed"); () }
  }
}
`

// TestEndToEnd_Strconv proves the canonical P1 program survives the
// whole toolchain: `gom build` emits the .go file, `go vet` accepts
// it, `go build` compiles it, and the binary prints "42".
func TestEndToEnd_Strconv(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: %.2fs on last run, skipping in short mode", 1.95)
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
	dir := writeFiles(t, map[string]string{"strconv_demo.gom": strconvGom})
	outDir := filepath.Join(dir, "mod")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	code, out, errout := invoke("build", "-o", outDir, filepath.Join(dir, "strconv_demo.gom"))
	if code != 0 {
		t.Fatalf("gom build: exit %d; stdout=%q stderr=%q", code, out, errout)
	}

	gomod := "module e2e\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	if err := os.WriteFile(filepath.Join(outDir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")

	vetCmd := testbin.GoCommand(t, gobin, outDir, env, ".", "vet", ".")
	if b, err := vetCmd.CombinedOutput(); err != nil {
		t.Fatalf("go vet: %v\n%s", err, b)
	}

	bin := filepath.Join(outDir, "prog")
	buildCmd := testbin.GoCommand(t, gobin, outDir, env, ".", "build", "-o", bin, ".")
	if b, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	runCmd := testbin.Command(bin)
	if b, err := runCmd.CombinedOutput(); err != nil {
		t.Fatalf("running binary: %v\n%s", err, b)
	} else if strings.TrimSpace(string(b)) != "42" {
		t.Fatalf("binary output %q, want %q", b, "42")
	}
}

// midblockGom has one E0402: a non-Unit expression mid-block, which
// carries the safe "discard the value with `ignore`" fix.
const midblockGom = `package main

fn compute (n: Int) -> Int = n + 1

fn main () -> Unit = {
  let x = compute 1
  x + compute 2
  ()
}
`

// TestFixAppliesSafeFix is the gom fix end-to-end: the E0402 safe
// fix lands in the source as `ignore (...)`, the stream reports one
// "applied" object plus the summary, and the fixed file checks
// clean.
func TestFixAppliesSafeFix(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"m.gom": midblockGom})
	p := filepath.Join(dir, "m.gom")

	code, out, errout := invoke("fix", p)
	if code != 0 {
		t.Fatalf("gom fix: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 {
		t.Fatalf("want applied + summary, got %v", lines)
	}
	a := lines[0]
	if a["kind"] != "applied" || a["code"] != "E0402" ||
		a["title"] != "discard the value with `ignore`" {
		t.Errorf("unexpected applied message: %v", a)
	}
	edits, _ := a["edits"].([]any)
	if len(edits) != 2 {
		t.Fatalf("applied edits = %v, want the two insertions", edits)
	}
	sum := lastSummary(t, out)
	if sum["ok"] != true {
		t.Errorf("summary = %v", sum)
	}
	outputs, _ := sum["outputs"].([]any)
	if len(outputs) != 1 || outputs[0] != p {
		t.Errorf("summary.outputs = %v, want [%s]", outputs, p)
	}

	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "ignore (x + compute 2)") {
		t.Fatalf("fix not applied: %q", got)
	}
	// The fixed file checks clean.
	if code, cout, _ := invoke("check", p); code != 0 {
		t.Fatalf("gom check after fix: exit %d; stdout=%q", code, cout)
	}
	// A second run has nothing left to apply.
	code, out, _ = invoke("fix", p)
	if code != 0 {
		t.Fatalf("second gom fix: exit %d", code)
	}
	if lines := jsonLines(t, out); len(lines) != 1 || lines[0]["kind"] != "summary" {
		t.Errorf("second run should emit only the summary: %v", lines)
	}
}

// TestFixAddsStdlibImportsOnceInCanonicalOrder covers the E0201
// import safe fix end to end: repeated uses of one unresolved stdlib
// module produce one import, and simultaneous same-point insertions
// concatenate in gom fmt's import order with one declaration separator.
func TestFixAddsStdlibImportsOnceInCanonicalOrder(t *testing.T) {
	t.Parallel()

	src := `package main

fn f () -> Int = {
  ignore (option.is_none (Some 1))
  ignore (list.length [1])
  ignore (list.length [2])
  0
}
`
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/m\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	dir := writeFiles(t, map[string]string{"go.mod": gomod, "m.gom": src})
	p := filepath.Join(dir, "m.gom")

	code, out, errout := invoke("fix", p)
	if code != 0 {
		t.Fatalf("gom fix: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	want := `package main

import "list"
import "option"

fn f () -> Int = {
  ignore (option.is_none (Some 1))
  ignore (list.length [1])
  ignore (list.length [2])
  0
}
`
	if string(got) != want {
		t.Fatalf("fixed source = %q, want %q", got, want)
	}
	lines := jsonLines(t, out)
	if len(lines) != 3 { // two applied messages + summary
		t.Fatalf("fix stream lines = %v, want two applied messages plus summary", lines)
	}
	if lines[0]["title"] != `add import "list"` || lines[1]["title"] != `add import "option"` {
		t.Errorf("applied order = %q / %q, want list then option", lines[0]["title"], lines[1]["title"])
	}
	if code, cout, _ := invoke("check", p); code != 0 {
		t.Fatalf("gom check after import fix: exit %d; stdout=%q", code, cout)
	}
}

// TestFixStdlibLabelsMigration covers the finite opt-in rewrite set:
// every wave118 stdlib label migration site, including a partial
// application that explicitly supplied the legacy labeled position and
// a short-name import alias. The rewritten file must typecheck under
// the migrated signatures.
func TestFixStdlibLabelsMigration(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/m\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	src := `package main

import "cmp"
import "str"
import l "list"

fn slice_lo_hi (s: String) -> String = str.slice 1 2 s

fn chained_slice (s: String) -> String = (str.slice 1 2) s

let partial_slice = str.slice 1 2

fn range_pairs () -> List Int = List.range 1 4

fn total (xs: List Int) -> Int = xs |> List.fold (fn acc x -> acc + x) 0

fn has_two (xs: List Int) -> Bool = xs |> cmp.member cmp.int_eq 2

fn eq_pair () -> cmp.Eq (Int, Int) = cmp.pair_eq cmp.int_eq cmp.int_eq

fn ord_pair () -> cmp.Ord (Int, Int) = cmp.pair_ord cmp.int_ord cmp.int_ord

fn eq_result () -> cmp.Eq (Result Int String) = cmp.result_eq cmp.int_eq cmp.string_eq

fn ord_result () -> cmp.Ord (Result Int String) = cmp.result_ord cmp.int_ord cmp.string_ord

fn join (xs: List Int) (ys: List Int) -> List Int = List.append xs ys

fn nested_join (xs: List Int) (ys: List Int) -> List Int = List.append (List.append xs ys) ys

fn alias_join (xs: List Int) (ys: List Int) -> List Int = l.append xs ys

fn main () -> Unit = ()
`
	dir := writeFiles(t, map[string]string{"go.mod": gomod, "m.gom": src})
	p := filepath.Join(dir, "m.gom")

	code, out, errout := invoke("fix", "-migration=stdlib-labels", p)
	if code != 0 {
		t.Fatalf("gom fix migration: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	applied := 0
	for _, line := range jsonLines(t, out) {
		if line["kind"] == "applied" {
			applied++
			if line["code"] != "W0012" {
				t.Errorf("applied code = %v, want W0012", line["code"])
			}
		}
	}
	if applied != 14 {
		t.Fatalf("applied migration fixes = %d, want 14; stream=%q", applied, out)
	}

	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	want := `package main

import "cmp"
import "str"
import l "list"

fn slice_lo_hi (s: String) -> String = str.slice 1 ~hi: 2 s

fn chained_slice (s: String) -> String = (str.slice 1 ~hi: 2) s

let partial_slice = str.slice 1 ~hi: 2

fn range_pairs () -> List Int = List.range 1 ~hi: 4

fn total (xs: List Int) -> Int = xs |> List.fold (fn acc x -> acc + x) ~acc: 0

fn has_two (xs: List Int) -> Bool = xs |> cmp.member cmp.int_eq ~x: 2

fn eq_pair () -> cmp.Eq (Int, Int) = cmp.pair_eq cmp.int_eq ~eb: cmp.int_eq

fn ord_pair () -> cmp.Ord (Int, Int) = cmp.pair_ord cmp.int_ord ~ob: cmp.int_ord

fn eq_result () -> cmp.Eq (Result Int String) = cmp.result_eq cmp.int_eq ~ee: cmp.string_eq

fn ord_result () -> cmp.Ord (Result Int String) = cmp.result_ord cmp.int_ord ~oe: cmp.string_ord

fn join (xs: List Int) (ys: List Int) -> List Int = List.append ~prefix: xs ~suffix: ys

fn nested_join (xs: List Int) (ys: List Int) -> List Int = List.append ~prefix: (List.append ~prefix: xs ~suffix: ys) ~suffix: ys

fn alias_join (xs: List Int) (ys: List Int) -> List Int = l.append ~prefix: xs ~suffix: ys

fn main () -> Unit = ()
`
	if string(got) != want {
		t.Fatalf("migrated source = %q, want %q", got, want)
	}
	if code, cout, _ := invoke("check", p); code != 0 {
		t.Fatalf("gom check after stdlib migration: exit %d; stdout=%q", code, cout)
	}

	code, out, _ = invoke("fix", "-migration=stdlib-labels", p)
	if code != 0 {
		t.Fatalf("second migration run: exit %d", code)
	}
	if lines := jsonLines(t, out); len(lines) != 1 || lines[0]["kind"] != "summary" {
		t.Fatalf("second migration stream = %v, want summary only", lines)
	}
}

// TestFixStdlibLabelsMigrationIsOptIn proves the legacy spelling is
// not rewritten by an ordinary `gom fix` run; the finite migration
// applies only when its set is named explicitly.
func TestFixStdlibLabelsMigrationIsOptIn(t *testing.T) {
	t.Parallel()

	src := `package main

fn join (xs: List Int) (ys: List Int) -> List Int = List.append xs ys

fn main () -> Unit = ()
`
	dir := writeFiles(t, map[string]string{"m.gom": src})
	p := filepath.Join(dir, "m.gom")

	code, out, errout := invoke("fix", p)
	if code != 0 {
		t.Fatalf("plain gom fix: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != src {
		t.Fatalf("plain fix rewrote stdlib migration source = %q, want unchanged", got)
	}

	code, out, errout = invoke("fix", "-migration=stdlib-labels", p)
	if code != 0 {
		t.Fatalf("migration gom fix: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, err = os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "List.append ~prefix: xs ~suffix: ys") {
		t.Fatalf("migration source = %q, want labeled append", got)
	}
}

// TestFixRejectsUnknownMigration keeps migration-set validation a
// usage error instead of silently running an unintended rewrite set.
func TestFixRejectsUnknownMigration(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"m.gom": "package main\n\nfn main () -> Unit = ()\n"})
	code, _, errout := invoke("fix", "-migration=bogus", filepath.Join(dir, "m.gom"))
	if code != 2 {
		t.Fatalf("exit = %d, want 2; stderr=%q", code, errout)
	}
	if !strings.Contains(errout, `unknown migration "bogus"`) {
		t.Fatalf("stderr = %q, want unknown migration", errout)
	}
}

// TestFixStdlibLabelsMigrationBoundaries keeps the manual boundary
// explicit: local shadowing is resolved away from the stdlib symbol,
// and a direct List.append pipeline operand needs expression
// restructuring rather than label insertion.
func TestFixStdlibLabelsMigrationBoundaries(t *testing.T) {
	t.Parallel()

	src := `package main

fn append (xs: List Int) (ys: List Int) -> List Int = xs

fn shadowed (xs: List Int) (ys: List Int) -> List Int = append xs ys

fn piped (xs: List Int) (ys: List Int) -> List Int = xs |> List.append ys

fn piped_back (xs: List Int) (ys: List Int) -> List Int = List.append ys <| xs

fn already (xs: List Int) (ys: List Int) -> List Int = List.append ~prefix: xs ~suffix: ys

fn main () -> Unit = ()
`
	dir := writeFiles(t, map[string]string{"m.gom": src})
	p := filepath.Join(dir, "m.gom")

	code, out, errout := invoke("fix", "-migration=stdlib-labels", p)
	if code != 0 {
		t.Fatalf("gom fix migration boundary: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	if lines := jsonLines(t, out); len(lines) != 1 || lines[0]["kind"] != "summary" {
		t.Fatalf("boundary migration stream = %v, want summary only", lines)
	}
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != src {
		t.Fatalf("boundary source changed = %q, want unchanged %q", got, src)
	}
}

// TestFixUsesSiblingScopeButWritesOnlyExplicitInputs checks the
// package-context boundary of file-scoped `gom fix`: sibling .gom
// files resolve the same package scope, so a sibling `result` record
// suppresses the erroneous stdlib import fix, while safe fixes in the
// sibling itself stay unapplied because it was not an explicit input.
func TestFixUsesSiblingScopeButWritesOnlyExplicitInputs(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/m\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	mainSrc := `package main

fn f () -> Int = result.length
`
	siblingSrc := `package main

type Box = { length: Int }

let result : Box = { length = 3 }

fn sibling_unused () -> Unit = {
  1 + 2
  ()
}
`
	dir := writeFiles(t, map[string]string{
		"go.mod":      gomod,
		"main.gom":    mainSrc,
		"sibling.gom": siblingSrc,
	})
	mainPath := filepath.Join(dir, "main.gom")
	siblingPath := filepath.Join(dir, "sibling.gom")

	code, out, errout := invoke("fix", mainPath)
	if code != 0 {
		t.Fatalf("gom fix: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	if lines := jsonLines(t, out); len(lines) != 1 || lines[0]["kind"] != "summary" {
		t.Fatalf("fix stream = %v, want summary only", lines)
	}
	got, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != mainSrc {
		t.Fatalf("explicit input changed: %q", got)
	}
	got, err = os.ReadFile(siblingPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != siblingSrc {
		t.Fatalf("auto sibling input changed: %q", got)
	}
}

func TestFixSiblingScopePathBoundaries(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/m\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	mainSrc := `package main

fn f () -> Int = result.length
`
	siblingSrc := `package main

type Box = { length: Int }

let result : Box = { length = 3 }
`

	// A metacharacter in the parent directory is data, not a filepath.Glob
	// pattern: sibling lookup still sees the definition and adds no import.
	dir := writeFiles(t, map[string]string{
		"[x/go.mod":      gomod,
		"[x/main.gom":    mainSrc,
		"[x/sibling.gom": siblingSrc,
	})
	mainPath := filepath.Join(dir, "[x", "main.gom")
	code, out, errout := invoke("fix", mainPath)
	if code != 0 {
		t.Fatalf("gom fix bracket dir: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != mainSrc {
		t.Fatalf("bracket-dir input changed: %q", got)
	}

	// Relative and absolute spellings of files in one package still form a
	// single compile group.
	dir = writeFiles(t, map[string]string{
		"go.mod":      gomod,
		"main.gom":    mainSrc,
		"sibling.gom": siblingSrc,
	})
	mainAbs := filepath.Join(dir, "main.gom")
	siblingAbs := filepath.Join(dir, "sibling.gom")
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	mainRel, err := filepath.Rel(cwd, mainAbs)
	if err != nil {
		t.Fatal(err)
	}
	code, out, errout = invoke("fix", mainRel, siblingAbs)
	if code != 0 {
		t.Fatalf("gom fix mixed paths: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, err = os.ReadFile(mainAbs)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != mainSrc {
		t.Fatalf("mixed-path input changed: %q", got)
	}
}

func TestBuildLinePathsAreOutputRelativeAcrossCwd(t *testing.T) {
	t.Setenv("GOM_BUILD_NOCACHE", "1")
	dir := writeFiles(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"sub/pkg/main.gom": `package main

fn eq (xs: List Int) (ys: List Int) -> Bool = xs == ys

fn main () -> Unit = ()
`,
	})
	outPath := filepath.Join(dir, "sub", "pkg", "main.go")

	t.Chdir(dir)
	code, out, errout := invoke("build", filepath.Join("sub", "pkg"))
	if code != 0 {
		t.Fatalf("gom build from module root: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	fromRoot, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir(filepath.Join(dir, "sub"))
	code, out, errout = invoke("build", "pkg")
	if code != 0 {
		t.Fatalf("gom build from subdirectory: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	fromSubdir, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(fromRoot) != string(fromSubdir) {
		t.Fatalf("generated output depends on invocation cwd\nroot:\n%s\nsubdir:\n%s", fromRoot, fromSubdir)
	}
	if !strings.Contains(string(fromSubdir), "//line main.gom:") {
		t.Fatalf("generated output does not use the output-relative source path:\n%s", fromSubdir)
	}
}

func TestBuildOutputLinePathIsRelativeToOutputDirectory(t *testing.T) {
	t.Setenv("GOM_BUILD_NOCACHE", "1")
	dir := writeFiles(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"sub/pkg/main.gom": `package main

fn main () -> Unit = ()
`,
	})
	outDir := filepath.Join(dir, "out", "nested")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(dir, "sub", "pkg", "main.gom")
	outPath := filepath.Join(outDir, "main.go")

	t.Chdir(dir)
	code, out, errout := invoke("build", "-o", filepath.Join("out", "nested"), input)
	if code != 0 {
		t.Fatalf("gom build -o from module root: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	fromRoot, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir(filepath.Join(dir, "sub"))
	code, out, errout = invoke("build", "-o", filepath.Join("..", "out", "nested"), filepath.Join("pkg", "main.gom"))
	if code != 0 {
		t.Fatalf("gom build -o from subdirectory: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	fromSubdir, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(fromRoot) != string(fromSubdir) {
		t.Fatalf("-o generated output depends on invocation cwd or input spelling\nroot:\n%s\nsubdir:\n%s", fromRoot, fromSubdir)
	}
	want := "//line ../../sub/pkg/main.gom:"
	if !strings.Contains(string(fromSubdir), want) {
		t.Fatalf("generated output does not use the output-relative source path %q:\n%s", want, fromSubdir)
	}
}

func TestBuildLinePathInWorkspaceIsOutputRelative(t *testing.T) {
	t.Setenv("GOM_BUILD_NOCACHE", "1")
	dir := writeFiles(t, map[string]string{
		"go.work":                  "go 1.27\n\nuse ./service\n",
		"service/go.mod":           "module example.com/service\n\ngo 1.27\n",
		"service/cmd/app/main.gom": "package main\n\nfn main () -> Unit = ()\n",
	})
	t.Chdir(dir)
	code, out, errout := invoke("build", filepath.Join("service", "cmd", "app"))
	if code != 0 {
		t.Fatalf("gom build in workspace: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "service", "cmd", "app", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "//line main.gom:") {
		t.Fatalf("workspace generated output does not use the output-relative source path:\n%s", generated)
	}
}

func TestBuildLinePathOutsideModuleIsOutputRelative(t *testing.T) {
	t.Setenv("GOM_BUILD_NOCACHE", "1")
	dir := writeFiles(t, map[string]string{
		"sub/main.gom": `package main

fn main () -> Unit = ()
`,
	})
	code, out, errout := invoke("build", filepath.Join(dir, "sub"))
	if code != 0 {
		t.Fatalf("gom build outside a module: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "sub", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "//line main.gom:") || strings.Contains(string(generated), "//line /") {
		t.Fatalf("outside-module generated output does not use the output-relative source path:\n%s", generated)
	}
}

func TestEndToEnd_LinePathDirectBinaryUsesRealSourcePath(t *testing.T) {
	if testing.Short() {
		t.Skip("long test: go build + exec, skipping in short mode")
	}
	t.Parallel()
	haveGo(t)

	dir := writeFiles(t, map[string]string{
		"cmd/app/main.gom": `package main

fn main () -> Unit = todo ()
`,
	})
	testModule(t, dir)

	code, out, errout := invoke("build", filepath.Join(dir, "cmd", "app"))
	if code != 0 {
		t.Fatalf("gom build: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	bin := filepath.Join(dir, "app")
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go toolchain on PATH")
	}
	buildCmd := testbin.GoCommand(t, gobin, dir, os.Environ(), "./cmd/app", "build", "-o", bin, "./cmd/app")
	if b, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	runCmd := testbin.Command(bin)
	b, err := runCmd.CombinedOutput()
	if err == nil {
		t.Fatalf("binary unexpectedly succeeded:\n%s", b)
	}
	got := string(b)
	realPath := filepath.Join("cmd", "app", "main.gom")
	doublePath := filepath.Join("cmd", "app", "cmd", "app", "main.gom")
	if !strings.Contains(got, realPath+":3") || strings.Contains(got, doublePath) {
		t.Fatalf("direct binary stack does not use the real .gom path %q without %q:\n%s", realPath, doublePath, got)
	}
}

func TestPhysicalInputKeyResolvesSymlinkBeforeDotDot(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	outside := t.TempDir()
	if err := os.Mkdir(filepath.Join(outside, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outside, "x.gom")
	baseFile := filepath.Join(base, "x.gom")
	for _, path := range []string{outsideFile, baseFile} {
		if err := os.WriteFile(path, []byte("package x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(outside, "sub"), filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}

	got := physicalInputKey(base + string(filepath.Separator) + "link" + string(filepath.Separator) + ".." + string(filepath.Separator) + "x.gom")
	want, err := filepath.EvalSymlinks(outsideFile)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Clean(want) {
		t.Fatalf("physicalInputKey(link/../x.gom) = %q, want %q", got, want)
	}
	if got == filepath.Clean(baseFile) {
		t.Fatalf("inputKey collapsed distinct files to %q", got)
	}
}

func TestFixDedupesAliasedInput(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/m\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	src := `package main

fn f () -> Int = resul.length [1]
`
	dir := writeFiles(t, map[string]string{"go.mod": gomod, "main.gom": src})
	abs := filepath.Join(dir, "main.gom")
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(cwd, abs)
	if err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("fix", rel, abs)
	if code != 0 {
		t.Fatalf("gom fix aliased input: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, err := os.ReadFile(abs)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(got), `import "result"`); n != 1 {
		t.Fatalf("aliased input import count = %d; file:\n%s", n, got)
	}
}

func TestFixMergesDirectoryAliasImportOnce(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/m\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"
	mainSrc := `package main

fn f () -> Int = resul.length [1]
`
	otherSrc := `package main

fn other () -> Int = 1
`
	dir := writeFiles(t, map[string]string{
		"go.mod":         gomod,
		"real/main.gom":  mainSrc,
		"real/other.gom": otherSrc,
	})
	if err := os.Symlink(filepath.Join(dir, "real"), filepath.Join(dir, "linkdir")); err != nil {
		t.Fatal(err)
	}
	mainPath := filepath.Join(dir, "real", "main.gom")
	otherAlias := filepath.Join(dir, "linkdir", "other.gom")
	code, out, errout := invoke("fix", mainPath, otherAlias)
	if code != 0 {
		t.Fatalf("gom fix directory aliases: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(got), `import "result"`); n != 1 {
		t.Fatalf("directory-alias import count = %d; file:\n%s", n, got)
	}
}

func TestFixDeduplicatesAliasedMultiEditFix(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"real/m.gom": midblockGom})
	if err := os.Symlink(filepath.Join(dir, "real"), filepath.Join(dir, "linkdir")); err != nil {
		t.Fatal(err)
	}
	realPath := filepath.Join(dir, "real", "m.gom")
	aliasPath := filepath.Join(dir, "linkdir", "m.gom")
	code, out, errout := invoke("fix", realPath, aliasPath)
	if code != 0 {
		t.Fatalf("gom fix file aliases: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, err := os.ReadFile(realPath)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(got), "ignore ("); n != 1 {
		t.Fatalf("aliased ignore count = %d; file:\n%s", n, got)
	}
}

// TestFixImportLeadingCommentAndAlias covers the two suppression or
// ownership boundaries of the E0201 import fix: a line-comment block
// stays with the import it introduced, while an alias import of the
// same stdlib package suppresses a duplicate default-name import.
func TestFixImportLeadingCommentAndAlias(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/m\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n"

	commented := `package main

import "option"
// str helpers
import "str"

fn f () -> Int = resul.length [1]
`
	dir := writeFiles(t, map[string]string{"go.mod": gomod, "m.gom": commented})
	p := filepath.Join(dir, "m.gom")
	if code, out, errout := invoke("fix", p); code != 0 {
		t.Fatalf("gom fix comment case: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, _ := os.ReadFile(p)
	want := `package main

import "option"
import "result"
// str helpers
import "str"

fn f () -> Int = resul.length [1]
`
	if string(got) != want {
		t.Fatalf("comment-case source = %q, want %q", got, want)
	}

	aliased := `package main

import r "result"

fn f () -> Int = resul.length [1]
`
	dir = writeFiles(t, map[string]string{"go.mod": gomod, "m.gom": aliased})
	p = filepath.Join(dir, "m.gom")
	if code, out, errout := invoke("fix", p); code != 0 {
		t.Fatalf("gom fix alias case: exit %d; stdout=%q stderr=%q", code, out, errout)
	}
	got, _ = os.ReadFile(p)
	if string(got) != aliased {
		t.Fatalf("alias-case source changed: %q", got)
	}
}

// TestFixSkipsNonSafe: placeholder fixes are not applied — the
// E0301 "add the missing arms" suggestion stays a suggestion and the
// stream is just the summary.
func TestFixSkipsNonSafe(t *testing.T) {
	t.Parallel()

	src := `package main

type Opt = | Some Int | None

fn is_some (o: Opt) -> Bool =
  match o {
    Some _ -> true
  }
`
	dir := writeFiles(t, map[string]string{"m.gom": src})
	p := filepath.Join(dir, "m.gom")

	code, out, _ := invoke("fix", p)
	if code != 0 {
		t.Fatalf("gom fix: exit %d; stdout=%q", code, out)
	}
	if lines := jsonLines(t, out); len(lines) != 1 || lines[0]["kind"] != "summary" {
		t.Fatalf("want only a summary line, got %v", lines)
	}
	got, _ := os.ReadFile(p)
	if string(got) != src {
		t.Errorf("file was modified by a placeholder fix: %q", got)
	}
	if sum := lastSummary(t, out); len(sum["outputs"].([]any)) != 0 {
		t.Errorf("summary.outputs = %v, want empty", sum["outputs"])
	}
}

// TestFixText renders the applied stream in text format: an
// "applied[CODE]" block per fix ending in the text trailer.
func TestFixText(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{"m.gom": midblockGom})
	code, out, _ := invoke("fix", "-format", "text", filepath.Join(dir, "m.gom"))
	if code != 0 {
		t.Fatalf("gom fix -format text: exit %d", code)
	}
	if !strings.Contains(out, "applied[E0402]: discard the value with `ignore`") {
		t.Errorf("text output missing applied block: %q", out)
	}
	if !strings.Contains(out, "--> ") || !strings.HasSuffix(out, "success\n") {
		t.Errorf("text output shape unexpected: %q", out)
	}
}

// TestExplainCode: `gom explain E0301` emits one explanation object
// plus the closing summary; lowercase codes are accepted.
func TestExplainCode(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("explain", "e0301")
	if code != 0 {
		t.Fatalf("gom explain: exit %d; stderr=%q", code, errout)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 {
		t.Fatalf("want explanation + summary, got %v", lines)
	}
	e := lines[0]
	if e["kind"] != "explanation" || e["code"] != "E0301" ||
		e["severity"] != "error" || e["title"] != "non-exhaustive match" {
		t.Errorf("unexpected explanation: %v", e)
	}
	for _, k := range []string{"phase", "spec", "explanation", "example"} {
		if _, ok := e[k]; !ok {
			t.Errorf("explanation missing %q: %v", k, e)
		}
	}
	if _, ok := e["retired"]; ok {
		t.Errorf("active code should omit retired: %v", e)
	}
	if sum := lastSummary(t, out); sum["ok"] != true {
		t.Errorf("summary = %v", sum)
	}
}

// TestExplainCodeErrors: malformed and unregistered codes are usage
// errors (exit 2), not diagnostics.
func TestExplainCodeErrors(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		arg  string
		want string
	}{
		{"bogus", "malformed code"},
		{"E9999", "no diagnostic code E9999"},
	} {
		code, out, errout := invoke("explain", tt.arg)
		if code != 2 || !strings.Contains(errout, tt.want) {
			t.Errorf("explain %s: exit %d stderr %q; want 2 and %q",
				tt.arg, code, errout, tt.want)
		}
		if out != "" {
			t.Errorf("explain %s: stdout = %q, want empty", tt.arg, out)
		}
	}
}

// TestExplainList: bare `gom explain` lists every registered code —
// full explanation objects in JSON, a compact index in text.
func TestExplainList(t *testing.T) {
	t.Parallel()

	code, out, _ := invoke("explain")
	if code != 0 {
		t.Fatalf("gom explain: exit %d", code)
	}
	lines := jsonLines(t, out)
	if len(lines) < 2 {
		t.Fatalf("want explanations + summary, got %v", lines)
	}
	if sum := lastSummary(t, out); sum["kind"] != "summary" {
		t.Fatalf("stream must end with summary: %v", sum)
	}
	seen := map[string]bool{}
	for _, e := range lines[:len(lines)-1] {
		if e["kind"] != "explanation" {
			t.Fatalf("non-explanation line in the stream: %v", e)
		}
		seen[e["code"].(string)] = true
	}
	for _, c := range []string{"E0301", "E0402", "E0305"} {
		if !seen[c] {
			t.Errorf("index stream missing %s", c)
		}
	}

	code, out, _ = invoke("explain", "-format", "text")
	if code != 0 {
		t.Fatalf("gom explain -format text: exit %d", code)
	}
	if !strings.Contains(out, "E0301  non-exhaustive match\n") {
		t.Errorf("text index missing E0301: %q", out)
	}
}

// TestExplainConcept: --concept looks up a concept card by id or
// alias without changing the positional error-code surface.
func TestExplainConcept(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("explain", "--concept", "type-prefixed-record-literal")
	if code != 0 {
		t.Fatalf("gom explain --concept: exit %d; stderr=%q", code, errout)
	}
	lines := jsonLines(t, out)
	if len(lines) != 2 {
		t.Fatalf("want concept + summary, got %v", lines)
	}
	c := lines[0]
	if c["kind"] != "concept" || c["id"] != "type-prefixed-record-literal" ||
		c["category"] != "syntax" {
		t.Errorf("unexpected concept: %v", c)
	}
	for _, k := range []string{"title", "summary", "spec", "guide", "related_codes", "example"} {
		if _, ok := c[k]; !ok {
			t.Errorf("concept missing %q: %v", k, c)
		}
	}

	code, out, errout = invoke("explain", "--concept", "type prefixed literal")
	if code != 0 {
		t.Fatalf("gom explain --concept alias: exit %d; stderr=%q", code, errout)
	}
	if got := jsonLines(t, out)[0]["id"]; got != "type-prefixed-record-literal" {
		t.Errorf("alias lookup id = %v", got)
	}

	code, out, errout = invoke("explain", "--concept", "nil")
	if code != 0 {
		t.Fatalf("gom explain --concept nil: exit %d; stderr=%q", code, errout)
	}
	if got := jsonLines(t, out)[0]["id"]; got != "nil-and-empty-values" {
		t.Errorf("nil lookup id = %v", got)
	}
}

// TestExplainConceptSearchAndIndex: --search is deterministic
// case-insensitive substring matching; --concepts is the catalog index.
func TestExplainConceptSearchAndIndex(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("explain", "--search", "CURRIED")
	if code != 0 {
		t.Fatalf("gom explain --search: exit %d; stderr=%q", code, errout)
	}
	lines := jsonLines(t, out)
	if len(lines) < 2 || lines[0]["kind"] != "concept" || lines[0]["id"] != "curried-application" {
		t.Fatalf("search stream = %v", lines)
	}
	if sum := lastSummary(t, out); sum["ok"] != true {
		t.Errorf("summary = %v", sum)
	} else if search, ok := sum["concept_search"].(map[string]any); !ok || search["results"] != float64(len(lines)-1) {
		t.Errorf("concept_search = %v, want results %d", sum["concept_search"], len(lines)-1)
	}

	code, out, errout = invoke("explain", "--concepts")
	if code != 0 {
		t.Fatalf("gom explain --concepts: exit %d; stderr=%q", code, errout)
	}
	lines = jsonLines(t, out)
	if len(lines) < 10 {
		t.Fatalf("concept index too small: %d lines", len(lines))
	}
	for _, c := range lines[:len(lines)-1] {
		if c["kind"] != "concept" {
			t.Fatalf("non-concept line in --concepts stream: %v", c)
		}
	}

	code, out, errout = invoke("explain", "--concepts", "-format", "text")
	if code != 0 {
		t.Fatalf("gom explain --concepts text: exit %d; stderr=%q", code, errout)
	}
	if !strings.Contains(out, "type-prefixed-record-literal  type-prefixed record literal\n") {
		t.Errorf("text concept index missing entry: %q", out)
	}
	if !strings.Contains(out, "newline-and-block-separation  newline and block separation\n") {
		t.Errorf("text concept index missing newline entry: %q", out)
	}
	if strings.Contains(out, "record-spread-arguments") {
		t.Errorf("text concept index still has replacement target: %q", out)
	}
}

// TestExplainConceptSearchZeroHit: a zero-hit search is still a
// successful query, but JSON makes the empty result machine-readable in
// the closing summary and text says so instead of exiting silently.
func TestExplainConceptSearchZeroHit(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("explain", "--search", "definitely-no-such-concept")
	if code != 0 {
		t.Fatalf("gom explain --search zero-hit: exit %d; stderr=%q", code, errout)
	}
	lines := jsonLines(t, out)
	if len(lines) != 1 || lines[0]["kind"] != "summary" {
		t.Fatalf("zero-hit JSON stream = %v, want summary only", lines)
	}
	sum := lines[0]
	search, ok := sum["concept_search"].(map[string]any)
	if !ok {
		t.Fatalf("summary missing concept_search: %v", sum)
	}
	if search["results"] != float64(0) {
		t.Errorf("concept_search.results = %v, want 0", search["results"])
	}
	queries, ok := search["queries"].([]any)
	if !ok || len(queries) != 1 || queries[0] != "definitely-no-such-concept" {
		t.Errorf("concept_search.queries = %v", search["queries"])
	}
	if errout != "" {
		t.Errorf("zero-hit JSON stderr = %q, want empty", errout)
	}

	code, out, errout = invoke("explain", "--search", "definitely-no-such-concept", "-format", "text")
	if code != 0 {
		t.Fatalf("gom explain --search zero-hit text: exit %d; stderr=%q", code, errout)
	}
	if out != "" {
		t.Errorf("zero-hit text stdout = %q, want empty", out)
	}
	if !strings.Contains(errout, "no matching concepts") {
		t.Errorf("zero-hit text stderr = %q, want no matching concepts", errout)
	}
}

// TestExplainConceptErrors: concept lookup failures and mixed input
// modes are usage errors.
func TestExplainConceptErrors(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--concept", "no-such-concept"}, "no concept"},
		{[]string{"--concept", "curried-application", "E0301"}, "cannot combine"},
		{[]string{"--search", "match", "E0301"}, "cannot combine"},
		{[]string{"--concepts", "E0301"}, "cannot combine"},
	} {
		code, out, errout := invoke(append([]string{"explain"}, tt.args...)...)
		if code != 2 || !strings.Contains(errout, tt.want) {
			t.Errorf("explain %v: exit %d stderr %q; want 2 and %q", tt.args, code, errout, tt.want)
		}
		if out != "" {
			t.Errorf("explain %v: stdout = %q, want empty", tt.args, out)
		}
	}
}

// TestSchema emits the message format's JSON Schema on stdout: a
// versioned document covering every kind of the spec section 12
// vocabulary.
func TestSchema(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("schema")
	if code != 0 {
		t.Fatalf("gom schema: exit %d; stderr=%q", code, errout)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("schema is not JSON: %v", err)
	}
	if doc["version"] != float64(1) || doc["$id"] != "gom:schema:message:1" {
		t.Errorf("schema identity = %v %v", doc["version"], doc["$id"])
	}
	defs, _ := doc["$defs"].(map[string]any)
	for _, k := range []string{"diagnostic", "summary", "applied", "explanation"} {
		if _, ok := defs[k]; !ok {
			t.Errorf("$defs missing %q", k)
		}
	}
	if code, _, errout := invoke("schema", "extra"); code != 2 || !strings.Contains(errout, "no arguments") {
		t.Errorf("gom schema extra: exit %d stderr %q; want usage error", code, errout)
	}
}

// TestList prints the importable stdlib short names — the same
// table `import "list"` resolves through, so `cmp` is listed even
// though it has no embedded .gomi.
func TestList(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("list")
	if code != 0 {
		t.Fatalf("gom list: exit %d; stderr=%q", code, errout)
	}
	got := strings.Fields(out)
	want := []string{"ascii", "cmp", "list", "option", "result", "str"}
	if len(got) != len(want) {
		t.Fatalf("gom list = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("gom list[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if code, _, errout := invoke("list", "extra"); code != 2 || !strings.Contains(errout, "no arguments") {
		t.Errorf("gom list extra: exit %d stderr %q; want usage error", code, errout)
	}

	var stderr strings.Builder
	if code := runList(nil, failWriter{}, &stderr); code != 2 {
		t.Errorf("gom list with failing writer: exit %d; want 2", code)
	}
}

// TestListExternal exercises `gom list -external`: the importable
// Gom packages of the working directory's module — the module root
// when it carries a .gomi, plus each subdirectory holding exactly
// one — enumerated by import path, skipping plain Go directories,
// nested modules, vendor trees and dot-directories. The package's
// TestMain pins GOFLAGS=-mod=mod, so vendor mode is off here;
// TestListExternalVendor covers the vendored enumeration.
func TestListExternal(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"go.mod":              "module example.com/exttest\n\ngo 1.27\n",
		"root.gomi":           "package exttest\n",
		"pkg/pkg.gomi":        "package pkg\n",
		"plain/plain.go":      "package plain\n",
		"vendor/dep/dep.gomi": "package dep\n",
		"inner/go.mod":        "module example.com/inner\n\ngo 1.27\n",
		"inner/inner.gomi":    "package inner\n",
		".hidden/h.gomi":      "package hidden\n",
	})
	t.Chdir(dir)

	code, out, errout := invoke("list", "-external")
	if code != 0 {
		t.Fatalf("gom list -external: exit %d; stderr=%q", code, errout)
	}
	got := strings.Fields(out)
	want := []string{"example.com/exttest", "example.com/exttest/pkg"}
	if len(got) != len(want) {
		t.Fatalf("gom list -external = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("gom list -external[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestListExternalVendor exercises the `-mod=mod` retry and the
// vendor walk: under vendor mode `go list -m all` fails, but the
// build list is still authoritative, so the enumeration falls
// back to reading it — the replaced dependency's .gomi packages
// are listed from its replace directory, and the vendored copy is
// listed by its vendored path (what dirOf resolves under vendor
// mode). The package's TestMain pins GOFLAGS=-mod=mod, which the
// go command reads as "ignore vendor/" — one run enables vendoring
// explicitly (-mod=vendor, which also defeats a `go env -w` saved
// -mod), the other leaves GOFLAGS empty with GOENV=off to exercise
// the go command's own default vendoring selection.
func TestListExternalVendor(t *testing.T) {
	for _, flags := range []string{"-mod=vendor", ""} {
		t.Run("GOFLAGS="+flags, func(t *testing.T) {
			t.Setenv("GOFLAGS", flags)
			t.Setenv("GOENV", "off")
			dir := writeFiles(t, map[string]string{
				"go.mod":       "module example.com/exttest\n\ngo 1.27\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
				"pkg/pkg.gomi": "package pkg\n",
				"dep/go.mod":   "module example.com/dep\n\ngo 1.27\n",
				"dep/dep.gomi": "package dep\n",
				// The manifest also claims the main module's own
				// package — dirOf resolves main-module paths
				// locally before vendor, so listing must keep
				// it: the manifest can only shadow external deps.
				"vendor/modules.txt":                  "# example.com/dep v0.0.0\n## explicit; go 1.27\nexample.com/dep\nexample.com/dep/sub\nexample.com/exttest/pkg\n",
				"vendor/example.com/dep/dep.gomi":     "package dep\n",
				"vendor/example.com/dep/sub/sub.gomi": "package sub\n",
			})
			t.Chdir(dir)

			code, out, errout := invoke("list", "-external")
			if code != 0 {
				t.Fatalf("gom list -external (vendored): exit %d; stderr=%q", code, errout)
			}
			got := strings.Fields(out)
			want := []string{"example.com/dep", "example.com/dep/sub", "example.com/exttest/pkg"}
			if len(got) != len(want) {
				t.Fatalf("gom list -external (vendored) = %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("gom list -external (vendored)[%d] = %q, want %q", i, got[i], want[i])
				}
			}
		})
	}
}

// TestListExternalWorkspaceOmitted exercises a workspace that does
// not `use` the module the command runs in: `go list -m all` names
// the workspace's build list, not this module, yet the module's own
// packages must still appear — dirOf resolves its imports against
// its own go.mod regardless of workspace membership.
func TestListExternalWorkspaceOmitted(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"go.work":      "go 1.27\n\nuse ./app\n",
		"app/go.mod":   "module example.com/app\n\ngo 1.27\n",
		"lib/go.mod":   "module example.com/lib\n\ngo 1.27\n",
		"lib/lib.gomi": "package lib\n",
		"lib/p/p.gomi": "package p\n",
	})
	t.Chdir(filepath.Join(dir, "lib"))

	code, out, errout := invoke("list", "-external")
	if code != 0 {
		t.Fatalf("gom list -external (workspace-omitted): exit %d; stderr=%q", code, errout)
	}
	got := strings.Fields(out)
	found := map[string]bool{}
	for _, p := range got {
		found[p] = true
	}
	for _, want := range []string{"example.com/lib", "example.com/lib/p"} {
		if !found[want] {
			t.Errorf("gom list -external missing %q, got %v", want, got)
		}
	}
}

// TestCanonicalImportStdlibNames pins canonicalImport to the
// gomimport table: every stdlib short name unfolds — `cmp` was
// missing from the hand-copied switch (wave41 lane B review).
func TestCanonicalImportStdlibNames(t *testing.T) {
	for _, name := range gomimport.StdlibShortNames() {
		want := "github.com/podhmo/gom/stdlib/" + name
		if got := canonicalImport(name); got != want {
			t.Errorf("canonicalImport(%q) = %q, want %q", name, got, want)
		}
	}
}

// failWriter is an io.Writer whose every Write fails — used to
// exercise the output-error paths commands must not swallow.
type failWriter struct{}

func (failWriter) Write([]byte) (int, error) {
	return 0, fmt.Errorf("injected write failure")
}

// TestInfoStdlibShortNameInspection exercises the read-only side of
// `gom info`: a stdlib short name resolves to that package's existing
// .gomi and prints it without drafting into the working directory.
func TestInfoStdlibShortNameInspection(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"list", "cmp", "ascii"} {
		code, out, errout := invoke("info", name)
		if code != 0 {
			t.Fatalf("gom info %s: exit %d; stderr=%q stdout=%q", name, code, errout, out)
		}
		if !strings.Contains(out, "package "+name+"\n") {
			t.Errorf("gom info %s stdout lacks the interface package clause:\n%s", name, out)
		}
		sum := lastSummary(t, errout)
		if sum["ok"] != true {
			t.Errorf("gom info %s summary.ok = %v, want true", name, sum["ok"])
		}
		wantPath := "stdlib/" + name + "/" + name + ".gomi"
		files, _ := sum["files"].([]any)
		if len(files) != 1 || files[0] != wantPath {
			t.Errorf("gom info %s summary.files = %v, want [%q]", name, files, wantPath)
		}
		if strings.Contains(errout, "/repos/") || strings.Contains(errout, "/pkg/mod/") {
			t.Errorf("gom info %s summary leaks a host absolute path: %s", name, errout)
		}
	}
	if _, err := os.Stat("list.gomi"); !os.IsNotExist(err) {
		t.Fatalf("stdlib inspection wrote list.gomi in the working directory (stat err=%v)", err)
	}

	code, _, errout := invoke("info", "list", "option")
	if code == 0 || !strings.Contains(errout, "exactly one short name") {
		t.Fatalf("multiple short names: exit %d, stderr=%q", code, errout)
	}
	code, _, errout = invoke("info", "-o", "x.gomi", "list")
	if code == 0 || !strings.Contains(errout, "read-only") {
		t.Fatalf("inspection with output file: exit %d, stderr=%q", code, errout)
	}

	var failErr strings.Builder
	code = run([]string{"info", "list"}, failWriter{}, &failErr)
	if code != 1 || !strings.Contains(failErr.String(), "E0003") {
		t.Fatalf("stdout write failure: exit %d, stderr=%q", code, failErr.String())
	}
	if sum := lastSummary(t, failErr.String()); sum["ok"] != false {
		t.Fatalf("stdout write failure summary.ok = %v, want false", sum["ok"])
	}
}

// TestInfoCompilerRegisteredInspection exercises the synthetic
// read-only inventory of members that have no .gomi artifact.
func TestInfoCompilerRegisteredInspection(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("info", "Go.Map")
	if code != 0 {
		t.Fatalf("gom info Go.Map: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	for _, want := range []string{
		"synthetic compiler-registered member inspection",
		"not a valid .gomi seed",
		"fn make [k comparable, v any] () -> Go.Map k v",
		"// backing: github.com/podhmo/gom/rt.MapMake",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("gom info Go.Map stdout missing %q:\n%s", want, out)
		}
	}
	sum := lastSummary(t, errout)
	if sum["ok"] != true {
		t.Errorf("gom info Go.Map summary.ok = %v, want true", sum["ok"])
	}

	code, out, errout = invoke("info", "List")
	if code != 0 {
		t.Fatalf("gom info List: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(out, "fn view [a any] (p0: List a) -> View a") {
		t.Errorf("gom info List missing compiler-added view:\n%s", out)
	}
	if strings.Contains(out, "fn map ") {
		t.Errorf("gom info List duplicates .gomi-owned members:\n%s", out)
	}

	code, _, errout = invoke("info", "-o", "x.gomi", "Chan")
	if code == 0 || !strings.Contains(errout, "synthetic and read-only") {
		t.Fatalf("compiler inspection with output file: exit %d, stderr=%q", code, errout)
	}
	code, _, errout = invoke("info", "Chan", "Ptr")
	if code == 0 || !strings.Contains(errout, "exactly one module name") {
		t.Fatalf("multiple compiler modules: exit %d, stderr=%q", code, errout)
	}
}

func TestInfoGoIntrinsicInspection(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("info", "Go")
	if code != 0 {
		t.Fatalf("gom info Go: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	for _, want := range []string{
		"synthetic compiler-registered namespace inspection for Go",
		"row namespace Go - compiler-owned Go interop namespace",
		"row type Func1 - raw Go func type constructor; details: gom info Go.Func1",
		"row adapter func1 - Gom-to-Go function adapter; details: gom info Go.func1",
		"row adapter fn1 - Go-to-Gom function adapter; details: gom info Go.fn1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("gom info Go stdout missing %q:\n%s", want, out)
		}
	}
	if sum := lastSummary(t, errout); sum["ok"] != true {
		t.Errorf("gom info Go summary.ok = %v, want true", sum["ok"])
	}

	code, out, errout = invoke("info", "Go.Func1")
	if code != 0 {
		t.Fatalf("gom info Go.Func1: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	for _, want := range []string{
		"row type Func1 - raw Go func type constructor",
		"row property parameters - 1 raw Go-view type argument",
		"row property results - 0..8 raw Go-view type arguments",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("gom info Go.Func1 stdout missing %q:\n%s", want, out)
		}
	}

	code, out, errout = invoke("info", "Go.fn1")
	if code != 0 {
		t.Fatalf("gom info Go.fn1: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	for _, want := range []string{
		"row adapter fn1 - convert a Go.Func1 raw func value to a curried Gom function value",
		"row property direction - go-to-gom",
		"row property output - curried Gom function in the Gom view",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("gom info Go.fn1 stdout missing %q:\n%s", want, out)
		}
	}
}

// TestInfoDraftWritesGomi exercises `gom info`: a package without an
// interface file gets a draft .gomi generated beside its sources, and
// a subsequent `gom check` accepts implementation and interface.
func TestInfoDraftWritesGomi(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"shapes/shapes.gom": `package shapes

type Shape =
  | Circle (radius: Float)
  | Rect (w: Float) (h: Float)

fn area (s: Shape) -> Float = match s {
  Circle r -> r;
  Rect w h -> w;
}
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "shapes"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "shapes", "shapes.gomi"))
	if err != nil {
		t.Fatalf("shapes.gomi not written: %v", err)
	}
	for _, want := range []string{"package shapes", "| Circle (radius: Float)", "fn area (s: Shape) -> Float"} {
		if !strings.Contains(string(gomi), want) {
			t.Errorf("draft missing %q:\n%s", want, gomi)
		}
	}
	code, out, _ = invoke("check", filepath.Join(dir, "shapes"))
	if code != 0 {
		t.Fatalf("gom check after info: exit %d; stdout=%q", code, out)
	}
	code, out, _ = invoke("build", filepath.Join(dir, "shapes"))
	if code != 0 {
		t.Fatalf("gom build after info: exit %d; stdout=%q", code, out)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "shapes", "shapes.go"))
	if err != nil {
		t.Fatalf("generated shapes.go not written: %v", err)
	}
	for _, want := range []string{"type Shape interface", "type Shape_Circle struct", "type Shape_Rect struct"} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("info round-trip did not keep public type emission %q:\n%s", want, generated)
		}
	}
}

// TestInfoCarriesMutableDirective: `gom info` keeps an existing
// .gomi's `//gom:mutable` directive on a type the regenerated draft
// still renders abstract (spec section 10 — the mark is an author's
// claim about an impl-invisible type, which nothing in the .gom
// sources can re-derive).
// TestInfoWriteFailureE0003: a .gomi draft that cannot be written
// (the read-only target refuses writeFile) is an E0003 diagnostic with
// ok:false and exit 1 — write failures are environment problems,
// never exit-2 internal errors (write-failure-e0003 decision).
func TestInfoWriteFailureE0003(t *testing.T) {
	t.Parallel()

	// Container root with CAP_DAC_OVERRIDE writes through the
	// read-only mode — the write branch cannot be forced there.
	if os.Geteuid() == 0 {
		t.Skip("root ignores the read-only file mode")
	}

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": "package lib\n\nfn f () -> Int = 1\n",
	})
	// Read-only target: fileEquals reads it fine, but writeFile
	// fails — the E0003 must come from the write branch, not the
	// read.
	gomi := filepath.Join(dir, "lib", "lib.gomi")
	if err := os.WriteFile(gomi, []byte("package lib\n\nfn f () -> String\n"), 0o444); err != nil {
		t.Fatal(err)
	}
	code, _, errout := invoke("info", filepath.Join(dir, "lib", "lib.gom"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (E0003 diagnostic); errout=%q", code, errout)
	}
	if !strings.Contains(errout, "E0003") {
		t.Fatalf("missing E0003 in the diagnostic stream: %q", errout)
	}
	if sum := lastSummary(t, errout); sum["ok"] != false {
		t.Fatalf("summary.ok = %v, want false", sum["ok"])
	}
}

func TestInfoDraftParenthesizesAppliedPositionalPayload(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Y = { value: Int }

type X =
  | A (Ptr Y)
`,
	})
	pkg := filepath.Join(dir, "lib")
	code, out, errout := invoke("info", "-o", "-", pkg)
	if code != 0 {
		t.Fatalf("gom info -o -: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(out, "| A (Ptr Y)") {
		t.Fatalf("draft dropped positional payload parentheses:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(pkg, "lib.gomi")); !os.IsNotExist(err) {
		t.Fatalf("gom info -o - wrote lib.gomi (stat err=%v)", err)
	}
	code, out, errout = invoke("info", pkg)
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	code, out, errout = invoke("check", pkg)
	if code != 0 {
		t.Fatalf("gom check after info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
}

func TestInfoCarriesMutableDirective(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Queue a = | QNil | QCons a (Queue a)

fn pop (q: Queue Int) -> Int = 0

fn push (q: Queue Int) (x: Int) -> Unit = ignore x
`,
		"lib/lib.gomi": `package lib

//gom:mutable Queue
type Queue a

fn push (q: Queue Int) (x: Int) -> Unit
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	// `pop` is new, so positive-only regeneration omits it.
	if strings.Contains(string(gomi), "pop") {
		t.Fatalf("draft emitted the new member:\n%s", gomi)
	}
	if !strings.Contains(string(gomi), "//gom:mutable Queue") {
		t.Fatalf("regenerated draft dropped //gom:mutable Queue:\n%s", gomi)
	}
}

func TestInfoCarriesAbstractDirective(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Queue a = | QNil | QCons a (Queue a)

fn empty () -> Queue Int = QNil
`,
		"lib/lib.gomi": `package lib

//gom:abstract Queue
type Queue a

fn empty () -> Queue Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	if !strings.Contains(text, "//gom:abstract Queue\ntype Queue a") {
		t.Fatalf("regenerated draft dropped abstract intent:\n%s", text)
	}
	if strings.Contains(text, "QNil") {
		t.Fatalf("abstract type became transparent:\n%s", text)
	}
	code, out, _ = invoke("build", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom build after abstract info: exit %d; stdout=%q", code, out)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "lib", "lib.go"))
	if err != nil {
		t.Fatalf("generated lib.go not written: %v", err)
	}
	for _, want := range []string{"type Queue[A any] interface", "type queue_QNil", "type queue_QCons"} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("abstract sum round-trip emission missing %q:\n%s", want, generated)
		}
	}
	if strings.Contains(string(generated), "type Queue_QNil") {
		t.Errorf("abstract sum variant stayed exported:\n%s", generated)
	}
}

func TestInfoCarriesAbstractAliasAsBareType(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias UserId = Int

fn make () -> UserId = 1
`,
		"lib/lib.gomi": `package lib

//gom:abstract UserId
type UserId

fn make () -> UserId
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	if !strings.Contains(text, "//gom:abstract UserId\ntype UserId") {
		t.Fatalf("abstract alias regenerated incorrectly:\n%s", text)
	}
	if strings.Contains(text, "type alias UserId\n") {
		t.Fatalf("bare abstract alias is not interface syntax:\n%s", text)
	}
}

func TestInfoCarriesPriorAliasSpelling(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Mode = Int

fn parse (mode: Mode) -> Int = mode
`,
		"lib/lib.gomi": `package lib

type alias Mode = Int

fn parse (mode: Mode) -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	if !strings.Contains(text, "fn parse (mode: Mode) -> Int") {
		t.Fatalf("regenerated draft dropped prior alias spelling:\n%s", text)
	}

	changed := `package lib

type alias Mode = String

fn parse (mode: Mode) -> String = mode
`
	if err := os.WriteFile(filepath.Join(dir, "lib", "lib.gom"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errout = invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info after alias change: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err = os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not reread: %v", err)
	}
	text = string(gomi)
	if !strings.Contains(text, "type alias Mode = String") || !strings.Contains(text, "fn parse (mode: String) -> String") {
		t.Fatalf("stale alias spelling survived an expanded signature change:\n%s", text)
	}
	if strings.Contains(text, "fn parse (mode: Mode) -> String") {
		t.Fatalf("alias spelling carried across an expanded signature change:\n%s", text)
	}
}

func TestCheckReportsAliasTargetMismatchWithoutPanic(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Mode = String

fn parse (mode: Mode) -> String = mode
`,
		"lib/lib.gomi": `package lib

type alias Mode = Int

fn parse (mode: Mode) -> Int
`,
	})
	code, out, errout := invoke("check", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom check alias mismatch: exit %d, want 1; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, "E0603") {
		t.Fatalf("alias mismatch did not produce E0603:\n%s", out)
	}
}

func TestInfoDoesNotCarryAliasSpellingWhenAliasTargetDrifts(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Mode = String

fn parse (mode: Int) -> Int = mode
`,
		"lib/lib.gomi": `package lib

type alias Mode = Int

fn parse (mode: Mode) -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if strings.Contains(text, "fn parse (mode: Mode) -> Int") {
		t.Fatalf("alias spelling carried even though the alias target drifted:\n%s", text)
	}
	if !strings.Contains(text, "type alias Mode = String") || !strings.Contains(text, "fn parse (mode: Int) -> Int") {
		t.Fatalf("expanded signature missing after alias target drift:\n%s", text)
	}
}

func TestInfoCarriesParameterizedAliasSpelling(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Box a = a

fn unbox (x: Box Int) -> Int = x
`,
		"lib/lib.gomi": `package lib

type alias Box a = a

fn unbox (x: Box Int) -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if !strings.Contains(text, "fn unbox (x: Box Int) -> Int") {
		t.Fatalf("regenerated draft dropped parameterized alias spelling:\n%s", text)
	}

	changed := `package lib

type alias Box a = List a

fn unbox (x: Int) -> Int = x
`
	if err := os.WriteFile(filepath.Join(dir, "lib", "lib.gom"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errout = invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info after alias change: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err = os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text = string(gomi)
	if strings.Contains(text, "fn unbox (x: Box Int) -> Int") {
		t.Fatalf("parameterized alias spelling carried even though the alias target drifted:\n%s", text)
	}
	if !strings.Contains(text, "type alias Box a = List a") || !strings.Contains(text, "fn unbox (x: Int) -> Int") {
		t.Fatalf("expanded parameterized alias signature missing after alias target drift:\n%s", text)
	}
}

func TestInfoCarriesPriorAliasSpellingInMethodDecl(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Mode = Int

type Handler = { tag: String }

@method(ServeHTTP)
fn (h: Handler) serve_http (mode: Mode) -> Unit = ()
`,
		"lib/lib.gomi": `package lib

type alias Mode = Int

type Handler = { tag: String }

@method(ServeHTTP)
fn (h: Handler) serve_http (mode: Mode) -> Unit
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if !strings.Contains(text, "@method(ServeHTTP)\nfn (h: Handler) serve_http (mode: Mode) -> Unit") {
		t.Fatalf("regenerated draft dropped method attribute or alias spelling:\n%s", text)
	}
}

func TestInfoCarriesLowercaseMethodName(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Greeter = { name: String }

@method(serve)
fn (g: Greeter) serve () -> String = g.name
`,
		"lib/lib.gomi": `package lib

type Greeter = { name: String }

@method(serve)
fn (g: Greeter) serve () -> String
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if !strings.Contains(text, "@method(serve)\nfn (g: Greeter) serve () -> String") {
		t.Fatalf("regenerated draft dropped lowercase method attribute:\n%s", text)
	}
}

func TestInfoDraftsLowercaseMethodName(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Greeter = { name: String }

@method(serve)
fn (g: Greeter) serve () -> String = g.name
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if !strings.Contains(text, "@method(serve)\nfn (g: Greeter) serve () -> String") {
		t.Fatalf("fresh draft dropped lowercase method attribute:\n%s", text)
	}
}

func TestInfoCarriedMethodDeclDoesNotDuplicateInterveningUnknownDirective(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Mode = Int
type Handler = { tag: String }

@method(ServeHTTP)
fn (h: Handler) serve_http (mode: Mode) -> Unit = ()
`,
		"lib/lib.gomi": `package lib

type alias Mode = Int
type Handler = { tag: String }

@method(ServeHTTP)
//gom:future serve
fn (h: Handler) serve_http (mode: Mode) -> Unit
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if n := strings.Count(text, "//gom:future serve"); n != 1 {
		t.Fatalf("unknown directive count = %d, want 1:\n%s", n, text)
	}
	if !strings.Contains(text, "@method(ServeHTTP)\nfn (h: Handler) serve_http (mode: Mode) -> Unit") {
		t.Fatalf("regenerated draft dropped method attribute or alias spelling:\n%s", text)
	}
}

func TestInfoCarriesPriorAliasSpellingInTypeBody(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Mode = Int

type Config = { mode: Mode }
`,
		"lib/lib.gomi": `package lib

type alias Mode = Int

type Config = { mode: Mode }
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if !strings.Contains(text, "type Config = { mode: Mode }") {
		t.Fatalf("regenerated draft dropped alias spelling in type body:\n%s", text)
	}
}

func TestInfoCarriedAliasSpellingFollowsChangedImportAlias(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go tm "time"

type alias Mode = tm.Duration

let time : Int = 1

fn parse (mode: Mode) (at: tm.Duration) -> tm.Duration = at
`,
		"lib/lib.gomi": `package lib

import go "time"

type alias Mode = time.Duration

fn parse (mode: Mode) (at: time.Duration) -> time.Duration
`,
	})
	info := func() string {
		t.Helper()
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
		if err != nil {
			t.Fatal(err)
		}
		return string(gomi)
	}
	text := info()
	if !strings.Contains(text, `import go time2 "time"`) {
		t.Fatalf("draft did not avoid the member-name import collision:\n%s", text)
	}
	if !strings.Contains(text, "fn parse (mode: Mode) (at: time2.Duration) -> time2.Duration") {
		t.Fatalf("carried alias spelling did not follow the rewritten import alias:\n%s", text)
	}
	if again := info(); again != text {
		t.Fatalf("carried alias spelling was not stable:\nfirst:\n%s\nsecond:\n%s", text, again)
	}
}

func TestInfoCarriesAliasSpellingWithCommentedDeclaration(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Mode = Int

type Config = { /* API v1.2 */ mode: Mode }
`,
		"lib/lib.gomi": `package lib

type alias Mode = Int

type Config = { /* API v1.2 */ mode: Mode }
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if !strings.Contains(text, "type Config = { /* API v1.2 */ mode: Mode }") {
		t.Fatalf("regenerated draft dropped commented alias spelling:\n%s", text)
	}
}

func TestInfoCarriedAliasSpellingIgnoresQuotesInComments(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go tm "time"

type alias Mode = tm.Duration

let time : Int = 1

fn parse (mode: Mode) (at: tm.Duration) -> tm.Duration = at
`,
		"lib/lib.gomi": `package lib

import go "time"

type alias Mode = time.Duration

fn parse (mode: Mode) (at: /* " */ time.Duration) -> time.Duration
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if strings.Contains(text, "time.Duration") {
		t.Fatalf("comment quote blocked qualifier rewrite, leaving stale alias:\n%s", text)
	}
	if !strings.Contains(text, "time2.Duration") {
		t.Fatalf("carried spelling did not use the rewritten import alias:\n%s", text)
	}
}

func TestInfoCarriesAliasSpellingWithBuiltinGoAny(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Box a = Go.Any

fn use (x: Box Go.Any) -> Unit = ()
`,
		"lib/lib.gomi": `package lib

type alias Box a = Go.Any

fn use (x: Box Go.Any) -> Unit
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if !strings.Contains(text, "fn use (x: Box Go.Any) -> Unit") {
		t.Fatalf("regenerated draft dropped alias spelling using builtin Go.Any:\n%s", text)
	}
}

func TestInfoDoesNotCarryQualifiedSpellingSplitByCommentWithoutImport(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Box a = Int

let (helper, other) = (1, 2)
`,
		"lib/lib.gomi": `package lib

import go "time"

type alias Box a = Int

let helper : Box time/*comment*/.Duration
let other : Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if strings.Contains(text, "time/*comment*/.Duration") && !strings.Contains(text, `import go "time"`) {
		t.Fatalf("carried spelling references an import absent from the regenerated draft:\n%s", text)
	}
	if !strings.Contains(text, "let helper: Int") {
		t.Fatalf("comment-split qualified spelling was not expanded after its import vanished:\n%s", text)
	}
}

func TestInfoDoesNotCarryAliasSpellingWithVanishedTypeArgumentImport(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Box a = Int

let (helper, other) = (1, 2)
`,
		"lib/lib.gomi": `package lib

import go "time"

type alias Box a = Int

let helper : Box time.Duration
let other : Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if strings.Contains(text, "time.Duration") && !strings.Contains(text, `import go "time"`) {
		t.Fatalf("carried spelling references an import absent from the regenerated draft:\n%s", text)
	}
	if !strings.Contains(text, "let helper: Int") {
		t.Fatalf("phantom alias argument spelling was not expanded after its import vanished:\n%s", text)
	}
}

func TestInfoCarriesMultiLetPrivateClaimsPerMember(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

let (helper, other) = (1, 2)

fn public () -> Int = helper + other
`,
		"lib/lib.gomi": `package lib

//gom:private let helper : Int
//gom:private let other : Int

fn public () -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	for _, want := range []string{"//gom:private let helper : Int", "//gom:private let other : Int"} {
		if !strings.Contains(text, want) {
			t.Errorf("regenerated draft dropped multi-let private claim %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"\nlet helper : Int", "\nlet other : Int"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("private multi-let member became public:\n%s", text)
		}
	}
	if !strings.Contains(text, "fn public () -> Int") {
		t.Errorf("public member missing:\n%s", text)
	}
}

func TestInfoMultiLetPrivateClaimsRepairPrivateReferenceConflict(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Hidden = { value: Int }

let (hidden_default, hidden_other) = ({ value = 1 }, { value = 2 })
`,
		"lib/lib.gomi": `package lib

//gom:private type Hidden
//gom:private let hidden_default : Hidden
//gom:private let hidden_other : Hidden
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if strings.Contains(errout, `"code":"`+"E0006"+`"`) {
		t.Fatalf("repaired multi-let private claims still conflicted: %q", errout)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	for _, want := range []string{"//gom:private type Hidden", "//gom:private let hidden_default : Hidden", "//gom:private let hidden_other : Hidden"} {
		if !strings.Contains(text, want) {
			t.Errorf("repaired draft dropped private claim %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"\nlet hidden_default: Hidden", "\nlet hidden_other: Hidden"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("repaired multi-let member became public:\n%s", text)
		}
	}
}

func TestInfoCarriesMultiLetPrivateClaimsPerMemberStdout(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

let (helper, other) = (1, 2)

fn public () -> Int = helper + other
`,
		"lib/lib.gomi": `package lib

//gom:private let helper : Int

let other : Int

fn public () -> Int
`,
	})
	code, out, errout := invoke("info", "-o", "-", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info -o -: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(out, "//gom:private let helper : Int") {
		t.Errorf("stdout draft dropped multi-let private claim:\n%s", out)
	}
	if strings.Contains(out, "\nlet helper: Int") {
		t.Errorf("private multi-let member became public in stdout draft:\n%s", out)
	}
	if !strings.Contains(out, "\nlet other: Int") {
		t.Errorf("public multi-let member missing from stdout draft:\n%s", out)
	}
	if strings.Contains(out, "//gom:private let other") {
		t.Errorf("public multi-let member became private in stdout draft:\n%s", out)
	}
	if !strings.Contains(out, "fn public () -> Int") {
		t.Errorf("public fn missing from stdout draft:\n%s", out)
	}
}

func TestInfoCarriesPrivateClaims(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Secret = { x: Int }

fn helper (x: Int) -> Int = x

fn public () -> Int = helper 1
`,
		"lib/lib.gomi": `package lib

//gom:private type Secret = { x : Int }
//gom:private fn helper (x: Int) -> Int

fn public () -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	for _, want := range []string{"//gom:private type Secret = { x : Int }", "//gom:private fn helper (x: Int) -> Int"} {
		if !strings.Contains(text, want) {
			t.Errorf("regenerated draft dropped private claim %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"\ntype Secret =", "\nfn helper (x: Int)"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("private member %q became public:\n%s", unwanted, text)
		}
	}
	if !strings.Contains(text, "fn public () -> Int") {
		t.Errorf("public member missing:\n%s", text)
	}

	changed := `package lib

type Secret = { x: Int }

fn helper (y: Int) -> Int = y

fn public () -> Int = helper 1
`
	if err := os.WriteFile(filepath.Join(dir, "lib", "lib.gom"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errout = invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info after signature change: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"W0005"+`"`) || !strings.Contains(errout, `"member":"helper"`) {
		t.Fatalf("stale private claim warning missing: %q", errout)
	}
	gomi, err = os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not reread: %v", err)
	}
	text = string(gomi)
	if strings.Contains(text, "\nfn helper (y: Int) -> Int") {
		t.Fatalf("stale private claim republished the member:\n%s", text)
	}
	if !strings.Contains(text, "//gom:private fn helper (x: Int) -> Int") {
		t.Fatalf("stale private claim was not preserved for review:\n%s", text)
	}
	code, out, _ = invoke("build", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom build after private-claim info: exit %d; stdout=%q", code, out)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "lib", "lib.go"))
	if err != nil {
		t.Fatalf("generated lib.go not written: %v", err)
	}
	if !strings.Contains(string(generated), "type secret int64") {
		t.Errorf("private-claimed type did not emit package-private:\n%s", generated)
	}
	if strings.Contains(string(generated), "type Secret") {
		t.Errorf("private-claimed type emitted exported:\n%s", generated)
	}
}

func TestInfoOmitsNewTypeReferencingPrivateType(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Hidden = { value: Int }

type Exposed =
  | ExposedHidden Hidden
`,
		"lib/lib.gomi": `package lib

//gom:private type Hidden
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if strings.Contains(errout, `"code":"`+"W0007"+`"`) {
		t.Fatalf("positive-only regeneration emitted obsolete new-draft suppression warning: %q", errout)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if !strings.Contains(text, "//gom:private type Hidden") {
		t.Fatalf("private claim missing:\n%s", text)
	}
	if strings.Contains(text, "type Exposed =") {
		t.Fatalf("new type referencing a hidden type became public:\n%s", text)
	}
}

func TestInfoExistingPublicPrivateReferenceConflict(t *testing.T) {
	prior := `package lib

type Worker = { value: Int }

type Exposed =
  | ExposedHidden Int

fn use_hidden (h: Int) -> Int

type alias HiddenAlias = Int

let hidden_default : Int

@method
fn (w: Worker) use_hidden_method (h: Int) -> Int
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Hidden = { value: Int }

type Worker = { value: Int }

type Exposed =
  | ExposedHidden Hidden

fn use_hidden (h: Hidden) -> Int = h.value

type alias HiddenAlias = Hidden

let hidden_default: Hidden = { value = 1 }

@method
fn (w: Worker) use_hidden_method (h: Hidden) -> Int = h.value
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0006"+`"`) {
		t.Fatalf("existing-public private-reference error missing: %q", errout)
	}
	for _, member := range []string{"Exposed", "use_hidden", "HiddenAlias", "hidden_default", "use_hidden_method"} {
		if !strings.Contains(errout, `"member":"`+member+`"`) {
			t.Fatalf("conflict for %s missing: %q", member, errout)
		}
	}
	if strings.Contains(errout, `"code":"`+"W0007"+`"`) {
		t.Fatalf("existing public member used new-draft suppression warning: %q", errout)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("write mode updated .gomi despite conflict:\n%s", got)
	}
}

func TestInfoExistingPublicPrivateReferenceConflictMultiLet(t *testing.T) {
	prior := `package lib

let hidden_default : Int
let hidden_other : Int
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Hidden = { value: Int }

let (hidden_default, hidden_other) = ({ value = 1 }, { value = 2 })
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	for _, member := range []string{"hidden_default", "hidden_other"} {
		if !strings.Contains(errout, `"member":"`+member+`"`) {
			t.Fatalf("conflict for %s missing: %q", member, errout)
		}
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("write mode updated .gomi despite multi-let conflict:\n%s", got)
	}
}

func TestInfoAbstractPublicTypeDoesNotConflictWithPrivateReference(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Hidden = { value: Int }

type Exposed =
  | ExposedHidden Hidden
`,
		"lib/lib.gomi": `package lib

//gom:private type Hidden

//gom:abstract Exposed
type Exposed
`,
	})

	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if strings.Contains(errout, `"code":"`+"E0006"+`"`) || strings.Contains(errout, `"code":"`+"W0007"+`"`) {
		t.Fatalf("abstract public type caused a private-reference diagnostic: %q", errout)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if !strings.Contains(text, "//gom:abstract Exposed\ntype Exposed") {
		t.Fatalf("abstract public type was not carried:\n%s", text)
	}
}

func TestInfoExistingPublicPrivateReferenceConflictStdout(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Hidden = { value: Int }

fn use_hidden (h: Hidden) -> Int = h.value
`,
		"lib/lib.gomi": `package lib

fn use_hidden (h: Int) -> Int
`,
	})

	code, out, errout := invoke("info", "-o", "-", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info -o -: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0006"+`"`) || !strings.Contains(errout, `"member":"use_hidden"`) {
		t.Fatalf("stdout-mode conflict diagnostic missing: %q", errout)
	}
	if out != "" {
		t.Fatalf("stdout-mode emitted a draft despite conflict: %q", out)
	}
}

func TestInfoPositiveOnlyOmitsNewMembersAndIsIdempotent(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go "time"

type Public = { value: Int }

type Internal = { value: Int }

type alias HiddenTime = time.Time

type Opaque = { secret: Int }

type Worker = { tag: String }

fn public (x: Public) -> Int = x.value

fn helper (x: Int) -> Int = x

let (hidden_a, hidden_b) = (1, 2)

@method
fn (w: Worker) work () -> Unit = ()
`,
		"lib/lib.gomi": `package lib

type Public = { value: Int }

type Worker = { tag: String }

fn public (x: Public) -> Public

@method
fn (w: Worker) work () -> Unit
`,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info --positive-only: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomiPath := filepath.Join(dir, "lib", "lib.gomi")
	text := readFile(t, gomiPath)
	if !strings.Contains(text, "fn public (x: Public) -> Int") {
		t.Fatalf("existing public signature did not follow inference:\n%s", text)
	}
	if !strings.Contains(text, "@method\nfn (w: Worker) work () -> Unit") {
		t.Fatalf("method contract was not preserved:\n%s", text)
	}
	for _, hidden := range []string{"fn helper", "type Internal", "HiddenTime", "hidden_a", "hidden_b", "//gom:private", "import go \"time\""} {
		if strings.Contains(text, hidden) {
			t.Fatalf("positive-only regeneration emitted %q:\n%s", hidden, text)
		}
	}

	code, out, errout = invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("second gom info --positive-only: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if again := readFile(t, gomiPath); again != text {
		t.Fatalf("positive-only regeneration is not idempotent:\nfirst:\n%s\nsecond:\n%s", text, again)
	}
}

func TestInfoBareDefaultsToPositiveOnlyRegeneration(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Public = { value: Int }

type Internal = { value: Int }

fn public (x: Public) -> Int = x.value

fn helper (x: Internal) -> Internal = x
`,
		"lib/lib.gomi": `package lib

type Public = { value: Int }

fn public (x: Public) -> Public
`,
	})

	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if !strings.Contains(text, "fn public (x: Public) -> Int") {
		t.Fatalf("existing public signature did not follow inference:\n%s", text)
	}
	for _, hidden := range []string{"fn helper", "type Internal", "//gom:private"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("bare regeneration emitted %q outside the positive surface:\n%s", hidden, text)
		}
	}
}

func TestInfoPositiveOnlyStalePrivateClaimDoesNotRepublish(t *testing.T) {
	t.Parallel()

	prior := `package lib

//gom:private fn helper (x: Int) -> Int

fn public () -> Int
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn helper (y: Int) -> Int = y

fn public () -> Int = helper 1
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info --positive-only: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"W0005"+`"`) {
		t.Fatalf("stale private claim warning missing: %q", errout)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if strings.Contains(text, "\nfn helper (y: Int) -> Int") {
		t.Fatalf("stale private claim republished the member:\n%s", text)
	}
	if !strings.Contains(text, "//gom:private fn helper (x: Int) -> Int") {
		t.Fatalf("stale private claim was not preserved for author review:\n%s", text)
	}
}

func TestInfoPositiveOnlyHiddenTypeReferenceStopsUpdate(t *testing.T) {
	t.Parallel()

	prior := `package lib

fn load () -> Int
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Config = { value: Int }

fn load () -> Config = { value = 1 }
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --positive-only: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0006"+`"`) || !strings.Contains(errout, `"member":"load"`) || !strings.Contains(errout, `"reference":"Config"`) {
		t.Fatalf("absence-based private-reference error missing: %q", errout)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("write mode updated .gomi despite hidden dependency:\n%s", got)
	}
}

func TestInfoPositiveOnlyKeepsEmptyPublicSurfaceEmpty(t *testing.T) {
	t.Parallel()

	prior := `package lib
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Internal = { value: Int }

fn helper (x: Internal) -> Internal = x
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info --positive-only: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("empty positive surface changed:\n%s", got)
	}
}

func TestInfoPositiveOnlyInitialDraftRemainsMaximal(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Internal = { value: Int }

fn helper (x: Internal) -> Internal = x
`,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info --positive-only: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	if !strings.Contains(text, "type Internal = { value: Int }") || !strings.Contains(text, "fn helper (x: Internal) -> Internal") {
		t.Fatalf("initial positive-only draft was not maximal:\n%s", text)
	}
}

func TestInfoPositiveOnlyKeepsPrivateClaimForDeletedImplementationMember(t *testing.T) {
	t.Parallel()

	prior := `package lib

import go "time"

//gom:private fn zero_time () -> time.Time

//gom:result-notaint public 0
fn public () -> Int
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn public () -> Int = 1
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info --positive-only: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("deleting a private implementation member changed the interface:\n%s", got)
	}
}

func TestInfoDropPrivateClaimsPreservesPublicAPIAndIsIdempotent(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go "time"

type Public = { value: Int }

type Internal = { value: Int }

type Opaque = { secret: Int }

type Worker = { tag: String }

fn public (x: Public) -> Int = x.value

fn helper (x: time.Time) -> time.Time = x

@method
fn (w: Worker) work () -> Unit = ()
`,
		"lib/lib.gomi": `package lib

import go "time"

//gom:private type Internal

//gom:private fn helper (x: time.Time) -> time.Time

//gom:abstract Opaque
type Opaque

type Public = { value: Int }

fn public (x: Public) -> Int

type Worker = { tag: String }

//gom:result-notaint work 0 1
@method
fn (w: Worker) work () -> Unit
`,
	})
	gomiPath := filepath.Join(dir, "lib", "lib.gomi")

	code, out, errout := invoke("info", "--drop-private-claims", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info --drop-private-claims: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"W0008"+`"`) {
		t.Fatalf("toolchain floor warning missing: %q", errout)
	}
	text := readFile(t, gomiPath)
	for _, want := range []string{
		"//gom:abstract Opaque\ntype Opaque",
		"type Public = { value: Int }",
		"fn public (x: Public) -> Int",
		"//gom:result-notaint work 0 1\n@method\nfn (w: Worker) work () -> Unit",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("public API fragment %q missing after migration:\n%s", want, text)
		}
	}
	for _, hidden := range []string{"//gom:private", "type Internal", "fn helper", "import go \"time\""} {
		if strings.Contains(text, hidden) {
			t.Fatalf("migration emitted %q:\n%s", hidden, text)
		}
	}

	code, out, errout = invoke("info", "--drop-private-claims", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("second migration: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if strings.Contains(errout, `"outputs":["`) {
		t.Fatalf("second migration was not idempotent: %q", errout)
	}
	if again := readFile(t, gomiPath); again != text {
		t.Fatalf("second migration changed the interface:\nfirst:\n%s\nsecond:\n%s", text, again)
	}
}

func TestInfoDropPrivateClaimsRejectsRepairPrivate(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom":  "package lib\n\nfn public () -> Int = 1\n",
		"lib/lib.gomi": "package lib\n\nfn public () -> Int\n",
	})

	code, out, errout := invoke("info", "--drop-private-claims", "--repair-private", filepath.Join(dir, "lib"))
	if code == 0 {
		t.Fatalf("contradictory flags succeeded; stderr=%q stdout=%q", errout, out)
	}
	if !strings.Contains(errout, "cannot be used with --repair-private") {
		t.Fatalf("flag conflict error missing: %q", errout)
	}
}

func TestInfoDropPrivateClaimsStopsWhenPublicSignatureWouldChange(t *testing.T) {
	t.Parallel()

	prior := `package lib

//gom:private fn helper () -> Int

fn public () -> Int
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn helper () -> Int = 1

fn public (x: Int) -> Int = x
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--drop-private-claims", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --drop-private-claims: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0611"+`"`) || !strings.Contains(errout, `"member":"public"`) || !strings.Contains(errout, `"reason":"signature_changed"`) {
		t.Fatalf("public API verification error missing: %q", errout)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("migration wrote despite public API change:\n%s", got)
	}
}

func TestInfoDropPrivateClaimsStopsWhenMetadataWouldChange(t *testing.T) {
	t.Parallel()

	prior := `package lib

fn pure (x: Int) -> Int

fn call (f: Unit -> Unit) -> Unit
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn pure (x: Int) -> Int = 1

fn call (f: Unit -> Unit) -> Unit = ()
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--drop-private-claims", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --drop-private-claims: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	for _, want := range []string{`"code":"` + "E0611" + `"`, `"member":"pure"`, `"reason":"result_notaint_contract_changed"`, `"member":"call"`, `"reason":"noescape_contract_changed"`} {
		if !strings.Contains(errout, want) {
			t.Fatalf("metadata verification error %q missing: %q", want, errout)
		}
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("migration wrote despite metadata change:\n%s", got)
	}
}

func TestInfoDropPrivateClaimsReportsPriorCompileDiagnostics(t *testing.T) {
	t.Parallel()

	prior := `package lib

this is broken
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn public () -> Int = 1
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--drop-private-claims", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --drop-private-claims: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0101"+`"`) {
		t.Fatalf("prior parse diagnostic missing: %q", errout)
	}
	if !strings.Contains(errout, `"code":"`+"E0611"+`"`) || !strings.Contains(errout, `"reason":"prior_interface_unverified"`) {
		t.Fatalf("migration verification error missing: %q", errout)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("migration wrote despite invalid prior:\n%s", got)
	}
}

func TestInfoDropPrivateClaimsMissingPublicMemberUsesPositiveOnlyDiagnostic(t *testing.T) {
	t.Parallel()

	prior := `package lib

//gom:private fn helper () -> Int

fn kept () -> Int

fn removed () -> Int
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn helper () -> Int = 1

fn kept () -> Int = 1
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--drop-private-claims", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --drop-private-claims: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0610"+`"`) || !strings.Contains(errout, `"member":"removed"`) || !strings.Contains(errout, `"reason":"missing_public_member"`) {
		t.Fatalf("positive-only missing member diagnostic missing: %q", errout)
	}
	if strings.Contains(errout, `"code":"`+"E0611"+`"`) {
		t.Fatalf("missing public member reached migration comparison despite E0610: %q", errout)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("migration wrote despite missing public member:\n%s", got)
	}
}

func TestInfoDropPrivateClaimsRequiresExistingInterface(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": "package lib\n\ntype Internal = { value: Int }\n\nfn public () -> Int = 1\n",
	})

	code, out, errout := invoke("info", "--drop-private-claims", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --drop-private-claims without prior .gomi: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0611"+`"`) || !strings.Contains(errout, `"reason":"missing_prior_interface"`) {
		t.Fatalf("missing prior interface error missing: %q", errout)
	}
	if _, err := os.Stat(filepath.Join(dir, "lib", "lib.gomi")); !os.IsNotExist(err) {
		t.Fatalf("migration created an initial interface unexpectedly: %v", err)
	}
}

func TestInfoPositiveOnlyStopsWhenPublicMemberDisappears(t *testing.T) {
	t.Parallel()

	prior := `package lib

fn kept () -> Int

fn removed () -> Int
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn kept () -> Int = 1
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --positive-only: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0610"+`"`) || !strings.Contains(errout, `"member":"removed"`) {
		t.Fatalf("missing public member diagnostic missing: %q", errout)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("write mode updated .gomi despite missing public member:\n%s", got)
	}
}

func TestInfoPositiveOnlyStopsWhenMethodContractDisappears(t *testing.T) {
	t.Parallel()

	prior := `package lib

type Worker = { tag: String }

@method
fn (w: Worker) work () -> Unit
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Worker = { tag: String }

fn work (w: Worker) -> Unit = ()
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --positive-only: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0610"+`"`) || !strings.Contains(errout, `"member":"work"`) {
		t.Fatalf("lost method contract diagnostic missing: %q", errout)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("write mode updated .gomi despite lost method contract:\n%s", got)
	}
}

func TestInfoPositiveOnlyStopsWhenMethodContractIsRenamed(t *testing.T) {
	t.Parallel()

	prior := `package lib

type Worker = { tag: String }

@method
fn (w: Worker) work () -> Unit
`
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Worker = { tag: String }

@method(WorkRenamed)
fn (w: Worker) work () -> Unit = ()
`,
		"lib/lib.gomi": prior,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("gom info --positive-only: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"E0610"+`"`) || !strings.Contains(errout, `"member":"work"`) || !strings.Contains(errout, `"reason":"method_contract_lost"`) {
		t.Fatalf("renamed method contract diagnostic missing: %q", errout)
	}
	if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
		t.Fatalf("write mode updated .gomi despite renamed method contract:\n%s", got)
	}
}

func TestInfoPositiveOnlyStopsWhenPriorInterfaceIsInvalid(t *testing.T) {
	t.Parallel()

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		prior := `package lib

fn broken (x: Int -> Int
`
		dir := writeFiles(t, map[string]string{
			"lib/lib.gom": `package lib

fn broken (x: Int) -> Int = x
`,
			"lib/lib.gomi": prior,
		})

		code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
		if code != 1 {
			t.Fatalf("gom info --positive-only: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
		}
		if !strings.Contains(errout, `"code":"`+"E0610"+`"`) || !strings.Contains(errout, `"reason":"invalid_prior_interface"`) {
			t.Fatalf("invalid prior diagnostic missing: %q", errout)
		}
		if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
			t.Fatalf("write mode updated .gomi despite invalid prior:\n%s", got)
		}
	})

	t.Run("package mismatch", func(t *testing.T) {
		t.Parallel()
		prior := `package other

fn broken (x: Int) -> Int
`
		dir := writeFiles(t, map[string]string{
			"lib/lib.gom": `package lib

fn broken (x: Int) -> Int = x
`,
			"lib/lib.gomi": prior,
		})

		code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
		if code != 1 {
			t.Fatalf("gom info --positive-only: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
		}
		if !strings.Contains(errout, `"code":"`+"E0610"+`"`) || !strings.Contains(errout, `"reason":"invalid_prior_interface"`) {
			t.Fatalf("mismatched prior diagnostic missing: %q", errout)
		}
		if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
			t.Fatalf("write mode updated .gomi despite mismatched prior:\n%s", got)
		}

		sep := string(filepath.Separator)
		uncleanOut := filepath.Join(dir, "lib") + sep + ".." + sep + "lib" + sep + "lib.gomi"
		code, out, errout = invoke("info", "-o", uncleanOut, filepath.Join(dir, "lib"))
		if code != 1 {
			t.Fatalf("gom info -o unclean canonical spelling: exit %d, want 1; stderr=%q stdout=%q", code, errout, out)
		}
		if !strings.Contains(errout, `"code":"`+"E0610"+`"`) || !strings.Contains(errout, `"reason":"invalid_prior_interface"`) {
			t.Fatalf("mismatched prior diagnostic missing for unclean canonical spelling: %q", errout)
		}
		if got := readFile(t, filepath.Join(dir, "lib", "lib.gomi")); got != prior {
			t.Fatalf("write mode updated .gomi through unclean canonical spelling:\n%s", got)
		}
	})
}

func TestInfoPositiveOnlyPreservesBareAbstractType(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Exposed = { value: Int }
`,
		"lib/lib.gomi": `package lib

type Exposed
`,
	})

	code, out, errout := invoke("info", "--positive-only", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info --positive-only: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
	prior := `package lib

type Exposed
`
	if text != prior {
		t.Fatalf("bare abstract type regeneration was not identity:\n%s", text)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestInfoPositiveOnlyPrivateReferenceEdgeCases(t *testing.T) {
	t.Run("type parameter payload", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"lib/lib.gom": `package lib

type Hidden a = { value: a }

type Exposed a =
  | ExposedHidden (Hidden a)
`,
			"lib/lib.gomi": `package lib

//gom:private type Hidden
`,
		})
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		if strings.Contains(errout, `"code":"`+"W0007"+`"`) {
			t.Fatalf("positive-only regeneration emitted obsolete new-draft suppression warning: %q", errout)
		}
		text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
		if strings.Contains(text, "type Exposed a =") {
			t.Fatalf("new type referencing a hidden type became public:\n%s", text)
		}
	})

	t.Run("exact private claim keeps import alias", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"lib/lib.gom": `package lib

import go tm "time"

type Hidden = { delay: tm.Duration }

type Exposed =
  | ExposedHidden Hidden
`,
			"lib/lib.gomi": `package lib

import go tm "time"

//gom:private type Hidden = { delay: tm.Duration }
`,
		})
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		if strings.Contains(errout, `"code":"`+"W0007"+`"`) {
			t.Fatalf("positive-only regeneration emitted obsolete imported suppression warning: %q", errout)
		}
		text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
		if !strings.Contains(text, `import go tm "time"`) || !strings.Contains(text, "//gom:private type Hidden = { delay: tm.Duration }") {
			t.Fatalf("exact private claim or its import alias was lost:\n%s", text)
		}
		if strings.Contains(text, "type Exposed =") {
			t.Fatalf("new type using an imported hidden type became public:\n%s", text)
		}
	})

	t.Run("multi file package", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"lib/hidden.gom": `package lib

type Hidden = { value: Int }
`,
			"lib/exposed.gom": `package lib

type Exposed =
  | ExposedHidden Hidden
`,
			"lib/lib.gomi": `package lib

//gom:private type Hidden
`,
		})
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		if strings.Contains(errout, `"code":"`+"W0007"+`"`) {
			t.Fatalf("positive-only regeneration emitted obsolete multi-file suppression warning: %q", errout)
		}
		text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
		if strings.Contains(text, "type Exposed =") {
			t.Fatalf("new multi-file type referencing a hidden type became public:\n%s", text)
		}
	})

	t.Run("stale exact claim stays hidden", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"lib/lib.gom": `package lib

type Hidden = { value: Int, other: Int }

type Exposed =
  | ExposedHidden Hidden
`,
			"lib/lib.gomi": `package lib

//gom:private type Hidden = { value: Int }
`,
		})
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		if !strings.Contains(errout, `"code":"`+"W0005"+`"`) {
			t.Fatalf("stale claim warning missing: %q", errout)
		}
		if strings.Contains(errout, `"code":"`+"W0007"+`"`) {
			t.Fatalf("stale public type caused a false private-reference warning: %q", errout)
		}
		text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
		if !strings.Contains(text, "//gom:private type Hidden = { value: Int }") {
			t.Fatalf("stale private claim was not preserved for review:\n%s", text)
		}
		if strings.Contains(text, "\ntype Hidden =") || strings.Contains(text, "\ntype Exposed =") {
			t.Fatalf("stale claim republished hidden implementation types:\n%s", text)
		}
	})

	t.Run("public declaration wins contradiction", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"lib/lib.gom": `package lib

type Hidden = { value: Int }

type Exposed =
  | ExposedHidden Hidden
`,
			"lib/lib.gomi": `package lib

//gom:private type Hidden

type Hidden = { value: Int }
`,
		})
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		if !strings.Contains(errout, `"code":"`+"W0006"+`"`) {
			t.Fatalf("contradictory claim warning missing: %q", errout)
		}
		if strings.Contains(errout, `"code":"`+"W0007"+`"`) {
			t.Fatalf("public contradiction winner caused a false private-reference warning: %q", errout)
		}
		text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
		if strings.Contains(text, "//gom:private type Hidden") {
			t.Fatalf("contradicted private claim survived:\n%s", text)
		}
		if !strings.Contains(text, "type Hidden =") {
			t.Fatalf("explicit public type declaration missing after contradictory claim:\n%s", text)
		}
		if strings.Contains(text, "type Exposed =") {
			t.Fatalf("new type became public after contradictory claim:\n%s", text)
		}
	})

	t.Run("suppression cascades", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"lib/lib.gom": `package lib

type Hidden = { value: Int }

type Middle =
  | MiddleHidden Hidden

type Outer =
  | OuterMiddle Middle
`,
			"lib/lib.gomi": `package lib

//gom:private type Hidden
`,
		})
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		if strings.Contains(errout, `"code":"`+"W0007"+`"`) {
			t.Fatalf("positive-only regeneration emitted obsolete cascade suppression warning: %q", errout)
		}
		text := readFile(t, filepath.Join(dir, "lib", "lib.gomi"))
		if strings.Contains(text, "type Middle =") || strings.Contains(text, "type Outer =") {
			t.Fatalf("new cascading types became public:\n%s", text)
		}
	})
}

func TestInfoRepairPrivateUpdatesStaleExactClaim(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn helper (y: Int) -> Int = y

fn public () -> Int = helper 1
`,
		"lib/lib.gomi": `package lib

//gom:private fn helper (x: Int) -> Int

fn public () -> Int
`,
	})
	code, out, errout := invoke("info", "--repair-private", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info --repair-private: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"W0005"+`"`) || !strings.Contains(errout, "repaired to the current canonical declaration") {
		t.Fatalf("repair warning missing: %q", errout)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if !strings.Contains(text, "//gom:private fn helper (y: Int) -> Int") {
		t.Fatalf("stale private claim was not repaired:\n%s", text)
	}
	if strings.Contains(text, "\nfn helper (y: Int) -> Int") {
		t.Fatalf("repaired private member became public:\n%s", text)
	}
	if !strings.Contains(text, "fn public () -> Int") {
		t.Fatalf("public member missing:\n%s", text)
	}
}

func TestInfoWarnsWhenPrivateClaimContradictsPublicDeclaration(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn helper (x: Int) -> Int = x
`,
		"lib/lib.gomi": `package lib

//gom:private fn helper (x: Int) -> Int

fn helper (x: Int) -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"W0006"+`"`) || !strings.Contains(errout, `"member":"helper"`) {
		t.Fatalf("contradictory private claim warning missing: %q", errout)
	}
	if !strings.Contains(errout, `"declaration":"fn helper (x: Int) -> Int"`) {
		t.Fatalf("warning lacks the canonical replacement declaration: %q", errout)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	if !strings.Contains(text, "\nfn helper (x: Int) -> Int") {
		t.Fatalf("explicit public declaration did not win:\n%s", text)
	}
	if strings.Contains(text, "//gom:private fn helper") {
		t.Fatalf("contradictory private claim survived regeneration:\n%s", text)
	}
}

func TestInfoContradictoryPrivateClaimWarningUsesCanonicalDeclaration(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type alias Mode = Int

fn parse (mode: Mode) -> Int = mode
`,
		"lib/lib.gomi": `package lib

//gom:private fn parse (mode: Int) -> Int

type alias Mode = Int

fn parse (mode: Mode) -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"declaration":"fn parse (mode: Int) -> Int"`) {
		t.Fatalf("warning declaration is not the canonical replacement: %q", errout)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	if !strings.Contains(string(gomi), "fn parse (mode: Mode) -> Int") {
		t.Fatalf("public alias spelling was not preserved:\n%s", gomi)
	}
}

func TestInfoWarnsWhenDurablePrivateTypeClaimContradictsPublicDeclaration(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Secret = { x: Int }
`,
		"lib/lib.gomi": `package lib

//gom:private type Secret

type Secret = { x: Int }
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"W0006"+`"`) || !strings.Contains(errout, `"member":"Secret"`) {
		t.Fatalf("contradictory durable private claim warning missing: %q", errout)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	if !strings.Contains(text, "\ntype Secret = { x: Int }") {
		t.Fatalf("explicit public type declaration did not win:\n%s", text)
	}
	if strings.Contains(text, "//gom:private type Secret") {
		t.Fatalf("contradictory durable private claim survived regeneration:\n%s", text)
	}
}

func TestInfoWarnsWhenExactPrivateTypeClaimIsStale(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Secret = { x: Int, extra: Int }

fn public () -> Int = 1
`,
		"lib/lib.gomi": `package lib

//gom:private type Secret = { x: Int }

fn public () -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"`+"W0005"+`"`) || !strings.Contains(errout, `"member":"Secret"`) {
		t.Fatalf("stale exact private type warning missing: %q", errout)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	if strings.Contains(text, "\ntype Secret = { x: Int, extra: Int }") {
		t.Fatalf("stale exact private type republished the member:\n%s", text)
	}
	if !strings.Contains(text, "//gom:private type Secret = { x: Int }") {
		t.Fatalf("stale exact private type claim was not preserved for review:\n%s", text)
	}
}

func TestInfoDurablePrivateTypeClaimSurvivesShapeChange(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Secret = { x: Int }

fn public () -> Int = 1
`,
		"lib/lib.gomi": `package lib

//gom:private type Secret

fn public () -> Int
`,
	})
	info := func() string {
		t.Helper()
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
		if err != nil {
			t.Fatalf("lib.gomi not written: %v", err)
		}
		return string(gomi)
	}

	text := info()
	if !strings.Contains(text, "//gom:private type Secret") {
		t.Fatalf("durable private type claim was not carried:\n%s", text)
	}
	if strings.Contains(text, "\ntype Secret =") {
		t.Fatalf("durable private type became public:\n%s", text)
	}

	changed := `package lib

type Secret =
  | Token String
  | Missing

fn public () -> Int = 1
`
	if err := os.WriteFile(filepath.Join(dir, "lib", "lib.gom"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	text = info()
	if !strings.Contains(text, "//gom:private type Secret") {
		t.Fatalf("durable private type claim did not survive a shape change:\n%s", text)
	}
	if strings.Contains(text, "\ntype Secret =") || strings.Contains(text, "| Token String") {
		t.Fatalf("changed private type shape became public:\n%s", text)
	}

	parameterized := `package lib

type Secret a = { x: a }

fn public () -> Int = 1
`
	if err := os.WriteFile(filepath.Join(dir, "lib", "lib.gom"), []byte(parameterized), 0o644); err != nil {
		t.Fatal(err)
	}
	text = info()
	if !strings.Contains(text, "//gom:private type Secret") {
		t.Fatalf("durable private type claim did not survive a parameter-count change:\n%s", text)
	}
	if strings.Contains(text, "\ntype Secret a =") {
		t.Fatalf("parameterized private type became public:\n%s", text)
	}
}

func TestInfoRegenerationOmitsNewMembers(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn public () -> Int = helper 1

fn helper (x: Int) -> Int = x

let hidden_value : Int = 2

type Hidden =
  | H1
  | H2 Int
`,
		"lib/lib.gomi": `package lib

fn public () -> Int
`,
	})
	info := func() string {
		t.Helper()
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
		if err != nil {
			t.Fatalf("lib.gomi not written: %v", err)
		}
		return string(gomi)
	}

	text := info()
	for _, hidden := range []string{
		"fn helper",
		"hidden_value",
		"type Hidden",
		"//gom:private",
	} {
		if strings.Contains(text, hidden) {
			t.Errorf("new member or claim %q was emitted:\n%s", hidden, text)
		}
	}
	if !strings.Contains(text, "\nfn public () -> Int") {
		t.Errorf("existing public member missing:\n%s", text)
	}
	if again := info(); again != text {
		t.Fatalf("second regeneration was not stable:\nfirst:\n%s\nsecond:\n%s", text, again)
	}
}

func TestInfoOutputPassesFmtCheck(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn public () -> Int = helper 1

fn helper (x: Int) -> Int = x

let answer : Int = 42

let hidden_value : Int = 2
`,
		"lib/lib.gomi": `package lib

fn public () -> Int

let answer: Int
`,
	})
	gomiPath := filepath.Join(dir, "lib", "lib.gomi")
	info := func() string {
		t.Helper()
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		gomi, err := os.ReadFile(gomiPath)
		if err != nil {
			t.Fatalf("lib.gomi not written: %v", err)
		}
		return string(gomi)
	}

	first := info()
	if !strings.Contains(first, "let answer: Int") {
		t.Errorf("formatted draft missing the existing public member:\n%s", first)
	}
	for _, hidden := range []string{"fn helper", "hidden_value", "//gom:private"} {
		if strings.Contains(first, hidden) {
			t.Errorf("formatted draft emitted new implementation detail %q:\n%s", hidden, first)
		}
	}
	code, out, errout := invoke("fmt", "--check", gomiPath)
	if code != 0 {
		t.Fatalf("gom info output did not pass gom fmt --check: exit %d; stderr=%q stdout=%q\n%s", code, errout, out, first)
	}
	if second := info(); second != first {
		t.Fatalf("formatted regeneration was not stable:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}

func TestInfoPublicDeclarationOverridesPrivateClaim(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn helper (x: Int) -> Int = x
`,
		"lib/lib.gomi": `package lib

//gom:private fn helper (x: Int) -> Int

fn helper (x: Int) -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	if !strings.Contains(text, "\nfn helper (x: Int) -> Int") {
		t.Fatalf("explicit public declaration missing:\n%s", text)
	}
	if strings.Contains(text, "//gom:private fn helper") {
		t.Fatalf("contradictory private claim survived an explicit public declaration:\n%s", text)
	}
}

func TestInfoRegenerationKeepsPrivateClaimImportsStable(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go "time"

fn public () -> Int = 1

fn helper (d: time.Duration) -> time.Duration = d
`,
		"lib/lib.gomi": `package lib

import go "time"

//gom:private fn helper (d: time.Duration) -> time.Duration

fn public () -> Int
`,
	})
	info := func() string {
		t.Helper()
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
		if err != nil {
			t.Fatalf("lib.gomi not written: %v", err)
		}
		return string(gomi)
	}

	text := info()
	if !strings.Contains(text, `import go "time"`) {
		t.Fatalf("private claim lost the import its signature needs:\n%s", text)
	}
	if !strings.Contains(text, "//gom:private fn helper (d: time.Duration) -> time.Duration") {
		t.Fatalf("existing private claim was not carried:\n%s", text)
	}
	if again := info(); again != text {
		t.Fatalf("imported private claim was not stable:\nfirst:\n%s\nsecond:\n%s", text, again)
	}
	if strings.Contains(info(), "\nfn helper (d: time.Duration)") {
		t.Fatalf("unchanged helper re-entered the public surface")
	}
}

func TestInfoFileInputIncludesSiblingPackageMembers(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/a.gom": `package lib

fn public_a () -> Int = 1
`,
		"lib/b.gom": `package lib

fn public_b () -> Int = 2
`,
		"lib/lib.gomi": `package lib

fn public_a () -> Int

fn public_b () -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib", "a.gom"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	for _, want := range []string{"fn public_a () -> Int", "fn public_b () -> Int"} {
		if !strings.Contains(text, want) {
			t.Errorf("file-input regeneration dropped sibling public member %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "//gom:private fn public_b") {
		t.Errorf("sibling public member became private:\n%s", text)
	}
}

func TestInfoFileInputTreatsBracketsInPathLiterally(t *testing.T) {
	t.Parallel()

	original := "package lib\n\nfn other () -> Int\n"
	dir := writeFiles(t, map[string]string{
		"lib[1]/a.gom":    "package lib\n\nfn public_a () -> Int = 1\n",
		"lib[1]/lib.gomi": "package lib\n\nfn public_a () -> Int\n",
		"lib1/b.gom":      "package lib\n\nfn other () -> Int = 2\n",
		"lib1/lib.gomi":   original,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib[1]", "a.gom"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	got, err := os.ReadFile(filepath.Join(dir, "lib1", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Fatalf("lib1/lib.gomi was overwritten through bracket glob expansion:\n%s", got)
	}
}

func TestInfoPrivateClaimFollowsChangedImportAlias(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go tm "time"

let time : Int = 1

fn helper (d: tm.Duration) -> tm.Duration = d
`,
		"lib/lib.gomi": `package lib

import go "time"

//gom:private fn helper (d: time.Duration) -> time.Duration
`,
	})
	info := func() string {
		t.Helper()
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
		if err != nil {
			t.Fatal(err)
		}
		return string(gomi)
	}
	text := info()
	if !strings.Contains(text, `import go time2 "time"`) || !strings.Contains(text, "//gom:private fn helper (d: time2.Duration) -> time2.Duration") {
		t.Fatalf("private claim did not follow the rewritten import alias:\n%s", text)
	}
	if again := info(); again != text {
		t.Fatalf("rewritten private claim was not stable:\nfirst:\n%s\nsecond:\n%s", text, again)
	}
}

func TestInfoSeparatesGomAndGoImportsOfOnePath(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import "github.com/podhmo/gom/testdata/spec/foreignpkg"
import go goforeign "github.com/podhmo/gom/testdata/spec/foreignpkg"

fn helper (x: goforeign.Point) -> goforeign.Point = x

fn public (x: foreignpkg.Point) -> foreignpkg.Point = x
`,
		"lib/lib.gomi": `package lib

import "github.com/podhmo/gom/testdata/spec/foreignpkg"
import go foreignpkg2 "github.com/podhmo/gom/testdata/spec/foreignpkg"

//gom:private fn helper (x: foreignpkg2.Point) -> foreignpkg2.Point

fn public (x: foreignpkg.Point) -> foreignpkg.Point
`,
	})
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repoRoot := filepath.Dir(filepath.Dir(wd))
	gomod := fmt.Sprintf("module example.com/infotest\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\nreplace github.com/podhmo/gom => %s\n", repoRoot)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	for _, want := range []string{
		`import "github.com/podhmo/gom/testdata/spec/foreignpkg"`,
		`import go foreignpkg2 "github.com/podhmo/gom/testdata/spec/foreignpkg"`,
		"//gom:private fn helper (x: foreignpkg2.Point) -> foreignpkg2.Point",
		"fn public (x: foreignpkg.Point) -> foreignpkg.Point",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("dual Gom/Go import draft missing %q:\n%s", want, text)
		}
	}
	code, out, errout = invoke("check", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom check: exit %d; stderr=%q stdout=%q\n%s", code, errout, out, text)
	}
}

func TestInfoBlankPriorImportDoesNotBecomeQualifier(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go "time"

fn public (d: time.Duration) -> time.Duration = d
`,
		"lib/lib.gomi": `package lib

import go _ "time"

fn public (d: Int) -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if strings.Contains(text, "_.") || strings.Contains(text, "import go _") {
		t.Fatalf("blank prior import leaked into a referenced qualifier:\n%s", text)
	}
	if !strings.Contains(text, `import go "time"`) {
		t.Fatalf("referenced import did not use a binding qualifier:\n%s", text)
	}
}

func TestInfoFileInputKeepsFileSymlinkInLinkingPackage(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"shared/shared.gom": "package lib\n\nfn shared () -> Int = 1\n",
		"shared/lib.gomi":   "package lib\n\nfn shared () -> Int\n",
		"local/local.gom":   "package lib\n\nfn local () -> Int = 2\n",
		"local/lib.gomi":    "package lib\n\nfn local () -> Int\n",
	})
	if err := os.Symlink(filepath.Join(dir, "shared", "shared.gom"), filepath.Join(dir, "local", "linked.gom")); err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("info", filepath.Join(dir, "local", "linked.gom"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	sharedIface, err := os.ReadFile(filepath.Join(dir, "shared", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	if string(sharedIface) != "package lib\n\nfn shared () -> Int\n" {
		t.Fatalf("linked source package interface was overwritten:\n%s", sharedIface)
	}
	localIface, err := os.ReadFile(filepath.Join(dir, "local", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(localIface)
	if !strings.Contains(text, "fn local () -> Int") {
		t.Fatalf("linking package interface dropped the existing local member:\n%s", text)
	}
	if strings.Contains(text, "fn shared") {
		t.Fatalf("positive-only regeneration widened the interface for a linked member:\n%s", text)
	}
}

func TestInfoFileInputResolvesSymlinkBeforeDotDot(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"real/other/a.gom":    "package lib\n\nfn public_a () -> Int = 1\n",
		"real/other/lib.gomi": "package lib\n\nfn public_a () -> Int\n",
		"other/a.gom":         "package wrong\n\nfn wrong () -> Int = 2\n",
		"other/wrong.gomi":    "package wrong\n\nfn wrong () -> Int\n",
	})
	if err := os.MkdirAll(filepath.Join(dir, "real", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "real", "sub"), filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(dir, "link") + string(filepath.Separator) + "../other/a.gom"
	code, out, errout := invoke("info", input)
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	wrong, err := os.ReadFile(filepath.Join(dir, "other", "wrong.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	if string(wrong) != "package wrong\n\nfn wrong () -> Int\n" {
		t.Fatalf("lexical sibling package was overwritten:\n%s", wrong)
	}
	got, err := os.ReadFile(filepath.Join(dir, "real", "other", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "fn public_a () -> Int") {
		t.Fatalf("resolved package interface was not drafted:\n%s", got)
	}
}

func TestInfoFileInputSkipsBrokenSiblingSymlink(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/a.gom":    "package lib\n\nfn public_a () -> Int = 1\n",
		"lib/lib.gomi": "package lib\n\nfn public_a () -> Int\n",
	})
	if err := os.Symlink(filepath.Join(dir, "missing.gom"), filepath.Join(dir, "lib", "broken.gom")); err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("info", filepath.Join(dir, "lib", "a.gom"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
}

func TestInfoImportAliasAvoidsMemberName(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go tm "time"

let time : Int = 1

fn helper (d: tm.Duration) -> tm.Duration = d
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(gomi)
	if !strings.Contains(text, `import go time2 "time"`) || !strings.Contains(text, "time2.Duration") {
		t.Fatalf("import alias did not avoid the member name:\n%s", text)
	}
	code, out, errout = invoke("check", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom check: exit %d; stderr=%q stdout=%q\n%s", code, errout, out, text)
	}
}

func TestInfoPriorImportAliasesSurviveNewCollisions(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

import go ht "html/template"
import go "text/template"

fn new_helper (h: ht.Template) -> ht.Template = h

fn helper (t: template.Template) -> template.Template = t
`,
		"lib/lib.gomi": `package lib

import go "text/template"

//gom:private fn helper (t: template.Template) -> template.Template
`,
	})
	info := func() string {
		t.Helper()
		code, out, errout := invoke("info", filepath.Join(dir, "lib"))
		if code != 0 {
			t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
		}
		gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
		if err != nil {
			t.Fatal(err)
		}
		return string(gomi)
	}
	text := info()
	if !strings.Contains(text, "//gom:private fn helper (t: template.Template) -> template.Template") {
		t.Fatalf("prior private claim did not keep its import alias:\n%s", text)
	}
	if strings.Contains(text, "\nfn helper (t: template.Template)") {
		t.Fatalf("unchanged helper re-entered the public surface:\n%s", text)
	}
	if again := info(); again != text {
		t.Fatalf("collision aliasing was not stable:\nfirst:\n%s\nsecond:\n%s", text, again)
	}
}

// TestInfoCarriesExternEscapeDirectives: extern implementations have no
// inspectable Gom body, so regeneration carries their prior noescape /
// result-notaint claims. Non-extern members are re-inferred instead — a
// stale prior claim must not survive a body that now leaks its parameter.
func TestInfoCarriesExternEscapeDirectives(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

@extern
fn keep (f: Unit -> Unit) -> Unit

@extern let keepv : (Unit -> Unit) -> Unit

@extern
fn moved (second: Unit -> Unit) (first: Unit -> Unit) -> Unit

fn leak (f: Unit -> Unit) -> Unit -> Unit = f
`,
		"lib/lib.gomi": `package lib

//gom:result-notaint keep 0
//gom:noescape keep 0
fn keep (f: Unit -> Unit) -> Unit

//gom:result-notaint keepv 0
//gom:noescape keepv 0
let keepv: (Unit -> Unit) -> Unit

//gom:noescape moved 0
fn moved (first: Unit -> Unit) (second: Unit -> Unit) -> Unit

//gom:result-notaint leak 0
//gom:noescape leak 0
fn leak (f: Unit -> Unit) -> Unit -> Unit
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	gomi, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(gomi)
	for _, want := range []string{
		"//gom:result-notaint keep 0\n//gom:noescape keep 0\nfn keep",
		"//gom:result-notaint keepv 0\n//gom:noescape keepv 0\nlet keepv",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("regenerated draft missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "//gom:noescape moved") {
		t.Errorf("regenerated draft carried a positional extern directive across a parameter reorder:\n%s", text)
	}
	for _, stale := range []string{"//gom:result-notaint leak", "//gom:noescape leak"} {
		if strings.Contains(text, stale) {
			t.Errorf("regenerated draft carried stale non-extern directive %q:\n%s", stale, text)
		}
	}
}

func TestInfoOutputDirectoryMergesSamePackageAcrossPathSpellings(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom":  "package lib\n\nfn public () -> Int = 1\n",
		"lib/lib.gomi": "package lib\n\nfn public () -> Int\n",
	})
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	absInput := filepath.Join(dir, "lib", "lib.gom")
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relInput, err := filepath.Rel(wd, absInput)
	if err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("info", "-o", outDir+string(filepath.Separator), relInput, absInput)
	if code != 0 {
		t.Fatalf("gom info -o: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	b, err := os.ReadFile(filepath.Join(outDir, "lib.gomi"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "fn public () -> Int") {
		t.Fatalf("merged package draft missing public member:\n%s", b)
	}
}

func TestInfoOutputDirectoryRejectsSamePackageNameCollision(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"one/lib.gom":  "package lib\n\nfn one () -> Int = 1\n",
		"one/lib.gomi": "package lib\n\nfn one () -> Int\n",
		"two/lib.gom":  "package lib\n\nfn two () -> Int = 2\n",
		"two/lib.gomi": "package lib\n\nfn two () -> Int\n",
	})
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(outDir, "lib.gomi")
	if err := os.WriteFile(outPath, []byte("sentinel\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("info", "-o", outDir+string(filepath.Separator), filepath.Join(dir, "one", "lib.gom"), filepath.Join(dir, "two", "lib.gom"))
	if code == 0 {
		t.Fatalf("gom info -o succeeded despite an output collision; stderr=%q stdout=%q", errout, out)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "sentinel\n" {
		t.Fatalf("colliding output was overwritten:\n%s", b)
	}
}

// TestInfoAlternateOutputSeedsItsOwnDirectives: `gom info -o` regenerates
// the file it overwrites. Once an alternate draft carries author-maintained
// extern directives, those — not only the canonical package interface's —
// seed the next regeneration.
func TestInfoAlternateOutputSeedsItsOwnDirectives(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

@extern
fn keep (f: Unit -> Unit) -> Unit
`,
		"lib/lib.gomi": `package lib

fn keep (f: Unit -> Unit) -> Unit
`,
		"lib/draft.gomi": `package lib

//gom:noescape keep 0
fn keep (f: Unit -> Unit) -> Unit
`,
		"lib/other.gomi": `package other

//gom:noescape keep 0
fn keep (f: Unit -> Unit) -> Unit
`,
		"elsewhere/lib.gomi": `package lib

//gom:noescape keep 0
fn keep (f: Unit -> Unit) -> Unit
`,
	})
	outPath := filepath.Join(dir, "lib", "draft.gomi")
	code, out, errout := invoke("info", "-o", outPath, filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info -o: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("alternate output not written: %v", err)
	}
	if !strings.Contains(string(b), "//gom:noescape keep 0\nfn keep") {
		t.Errorf("alternate output lost its own extern directive:\n%s", b)
	}

	otherPath := filepath.Join(dir, "lib", "other.gomi")
	code, out, errout = invoke("info", "-o", otherPath, filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info -o other package draft: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	b, err = os.ReadFile(otherPath)
	if err != nil {
		t.Fatalf("other package output not written: %v", err)
	}
	if strings.Contains(string(b), "//gom:noescape keep") {
		t.Errorf("draft inherited extern guarantees across a package boundary:\n%s", b)
	}

	elsewherePath := filepath.Join(dir, "elsewhere", "lib.gomi")
	code, out, errout = invoke("info", "-o", elsewherePath, filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info -o same-named package draft elsewhere: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	b, err = os.ReadFile(elsewherePath)
	if err != nil {
		t.Fatalf("same-named output not written: %v", err)
	}
	if strings.Contains(string(b), "//gom:noescape keep") {
		t.Errorf("draft inherited extern guarantees from a same-named package in another directory:\n%s", b)
	}

	// Make the next regeneration observable: a correct run drops the
	// plain comment marker, while a successful no-op would leave it.
	b, err = os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read alternate before symlink run: %v", err)
	}
	seeded := strings.Replace(string(b), "//gom:noescape keep 0", "// regeneration marker\n//gom:noescape keep 0", 1)
	if err := os.WriteFile(outPath, []byte(seeded), 0o666); err != nil {
		t.Fatalf("mark alternate before symlink run: %v", err)
	}

	aliasDir := filepath.Join(dir, "alias")
	if err := os.Symlink(filepath.Join(dir, "lib"), aliasDir); err != nil {
		t.Fatalf("symlink alias: %v", err)
	}
	code, out, errout = invoke("info", "-o", filepath.Join(aliasDir, "draft.gomi"), filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info -o through directory symlink: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	b, err = os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("symlinked output not written: %v", err)
	}
	if strings.Contains(string(b), "// regeneration marker") {
		t.Errorf("symlinked run did not regenerate the draft:\n%s", b)
	}
	if !strings.Contains(string(b), "//gom:noescape keep 0\nfn keep") {
		t.Errorf("draft lost its own extern directive through a symlinked directory:\n%s", b)
	}
}

// TestCheckMissingInterface verifies spec 7 rule 4: a library package
// with no <package>.gomi is E0601.
func TestCheckMissingInterface(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": "package lib\n\nfn f () -> Int = 1\n",
	})
	code, out, _ := invoke("check", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("exit %d, want 1; stdout=%q", code, out)
	}
	lines := jsonLines(t, out)
	if lines[0]["code"] != "E0601" {
		t.Errorf("first diagnostic = %v, want E0601", lines[0])
	}
}

// TestCheckInterfaceStructTagTextSanitizesControl: a struct tag is
// attacker-controlled text that reaches E0603's message. Text output
// renders terminal controls visibly, while the JSON payload keeps the
// exact machine-facing value.
func TestCheckInterfaceStructTagTextSanitizesControl(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom":  "package lib\n\ntype R = { v: Int `json:\"a\x1b[2Kb\"` }\n",
		"lib/lib.gomi": "package lib\n\ntype R = { v: Int `json:\"safe\"` }\n",
	})
	code, text, errout := invoke("check", "-format", "text", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("text check exit %d, want 1; stdout=%q stderr=%q", code, text, errout)
	}
	if strings.Contains(text, "\x1b") {
		t.Fatalf("text output contains raw ESC:\n%s", text)
	}
	if !strings.Contains(text, "␛[2K") {
		t.Fatalf("text output missing visible ESC replacement:\n%s", text)
	}

	code, out, _ := invoke("check", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("json check exit %d, want 1; stdout=%q", code, out)
	}
	var found bool
	for _, l := range jsonLines(t, out) {
		if l["code"] != "E0603" {
			continue
		}
		found = true
		if !strings.Contains(l["message"].(string), "\x1b[2K") {
			t.Errorf("JSON message lost exact control text: %q", l["message"])
		}
		data := l["data"].(map[string]any)
		if data["implementation_tag"] != "json:\"a\x1b[2Kb\"" {
			t.Errorf("implementation_tag = %q, want exact control text", data["implementation_tag"])
		}
	}
	if !found {
		t.Fatalf("missing E0603 in %q", out)
	}
}

// TestCheckInterfaceMismatch verifies spec 7 rule 6: implementation
// signatures must match the .gomi (type vars may only be renamed).
func TestCheckInterfaceMismatch(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom":  "package lib\n\nfn f () -> Int = 1\n",
		"lib/lib.gomi": "package lib\n\nfn f () -> String\nfn ghost () -> Int\n",
	})
	code, out, _ := invoke("check", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("exit %d, want 1; stdout=%q", code, out)
	}
	var codes []string
	for _, l := range jsonLines(t, out) {
		if c, ok := l["code"].(string); ok {
			codes = append(codes, c)
		}
	}
	if len(codes) != 2 || codes[0] != "E0603" || codes[1] != "E0603" {
		t.Errorf("diagnostic codes = %v, want [E0603 E0603]", codes)
	}
}

// A .gomi that pins a Go method name (@method or @method(GoName))
// makes the emitted name part of the contract: an impl emitting a
// different name is E0609, a matching one passes.
func TestCheckMethodNameMismatch(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom":  "package lib\n\ntype Handler = { tag: String }\n\n@method(ServeHTTP)\nfn (h: Handler) serve_http (w: Int) -> Unit = ()\n",
		"lib/lib.gomi": "package lib\n\ntype Handler = { tag: String }\n\n@method(ServeHttp)\nfn (h: Handler) serve_http (w: Int) -> Unit\n",
	})
	code, out, _ := invoke("check", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("exit %d, want 1; stdout=%q", code, out)
	}
	var codes []string
	var got map[string]any
	for _, l := range jsonLines(t, out) {
		if c, ok := l["code"].(string); ok {
			codes = append(codes, c)
			got = l
		}
	}
	if len(codes) != 1 || codes[0] != "E0609" {
		t.Fatalf("diagnostic codes = %v, want [E0609]", codes)
	}
	if data, ok := got["data"].(map[string]any); !ok ||
		data["interface_method_name"] != "ServeHttp" ||
		data["implementation_method_name"] != "ServeHTTP" {
		t.Errorf("E0609 data = %v, want interface=ServeHttp implementation=ServeHTTP", got["data"])
	}

	// The same pair with the verbatim name on both sides passes.
	dir2 := writeFiles(t, map[string]string{
		"lib/lib.gom":  "package lib\n\ntype Handler = { tag: String }\n\n@method(ServeHTTP)\nfn (h: Handler) serve_http (w: Int) -> Unit = ()\n",
		"lib/lib.gomi": "package lib\n\ntype Handler = { tag: String }\n\n@method(ServeHTTP)\nfn (h: Handler) serve_http (w: Int) -> Unit\n",
	})
	if code, out, _ := invoke("check", filepath.Join(dir2, "lib")); code != 0 {
		t.Fatalf("matching names: exit %d, want 0; stdout=%q", code, out)
	}
}

// An abstract .gomi receiver can carry the @method contract: a matching
// record implementation passes, while an ordinary same-shaped function
// misses the method contract and reports E0609.
func TestCheckMethodAbstractReceiver(t *testing.T) {
	t.Parallel()

	gom := "package lib\n\ntype Handler = { tag: String }\n\n@method(ServeHTTP)\nfn (h: Handler) serve_http (w: Int) -> Unit = ()\n"
	gomi := "package lib\n\ntype Handler\n\n@method(ServeHTTP)\nfn (h: Handler) serve_http (w: Int) -> Unit\n"
	dir := writeFiles(t, map[string]string{
		"lib/lib.gom":  gom,
		"lib/lib.gomi": gomi,
	})
	if code, out, _ := invoke("check", filepath.Join(dir, "lib")); code != 0 {
		t.Fatalf("abstract receiver contract: exit %d, want 0; stdout=%q", code, out)
	}

	plain := "package lib\n\ntype Handler = { tag: String }\n\nfn serve_http (h: Handler) (w: Int) -> Unit = ()\n"
	dir2 := writeFiles(t, map[string]string{
		"lib/lib.gom":  plain,
		"lib/lib.gomi": gomi,
	})
	code, out, _ := invoke("check", filepath.Join(dir2, "lib"))
	if code != 1 {
		t.Fatalf("missing method contract: exit %d, want 1; stdout=%q", code, out)
	}
	var codes []string
	for _, l := range jsonLines(t, out) {
		if c, ok := l["code"].(string); ok {
			codes = append(codes, c)
		}
	}
	if len(codes) != 1 || codes[0] != "E0609" {
		t.Fatalf("diagnostic codes = %v, want [E0609]", codes)
	}
}

// A .gomi named correctly for its directory's package but declaring
// a different package clause is a conformance error: E0603 at the
// interface's own clause. The clause comparison needs the
// implementation's package name wired into the surface — it was
// silently "" before, so the mismatch never reported.
func TestCheckInterfaceClauseMismatch(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom":  "package lib\n\nfn f () -> Int = 1\n",
		"lib/lib.gomi": "package other\n\nfn f () -> Int\n",
	})
	code, out, _ := invoke("check", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("exit %d, want 1; stdout=%q", code, out)
	}
	var codes []string
	var clause map[string]any
	for _, l := range jsonLines(t, out) {
		if c, ok := l["code"].(string); ok {
			codes = append(codes, c)
			clause = l
		}
	}
	if len(codes) != 1 || codes[0] != "E0603" {
		t.Fatalf("diagnostic codes = %v, want [E0603]", codes)
	}
	if data, ok := clause["data"].(map[string]any); !ok ||
		data["interface_package"] != "other" || data["implementation_package"] != "lib" {
		t.Errorf("E0603 data = %v, want interface=other implementation=lib", clause["data"])
	}
}

// A stray .gomi — `mismatch.gomi` beside `package other` files that
// want `other.gomi` — is discovered on disk, not an input, so its
// source never joined srcs: the E0604 span into it failed emission
// with "no source registered" (ExitInternal) instead of reporting.
// The discovered file's source is registered at discovery now.
func TestCheckStrayInterfaceSpanResolves(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"mismatch/mismatch.gom":  "package other\n\nfn f () -> Int = 1\n",
		"mismatch/mismatch.gomi": "package other\n\nfn f () -> Int\n",
	})
	code, out, errs := invoke("check", filepath.Join(dir, "mismatch", "mismatch.gom"))
	if code != 1 {
		t.Fatalf("exit %d, want 1 (was 2 on unresolvable span); stderr=%q", code, errs)
	}
	var codes []string
	var straySpan map[string]any
	for _, l := range jsonLines(t, out) {
		if c, ok := l["code"].(string); ok {
			codes = append(codes, c)
			if c == "E0604" {
				straySpan, _ = l["span"].(map[string]any)
			}
		}
	}
	if len(codes) != 2 || codes[0] != "E0601" || codes[1] != "E0604" {
		t.Fatalf("diagnostic codes = %v, want [E0601 E0604]", codes)
	}
	if f, _ := straySpan["file"].(string); !strings.HasSuffix(f, "mismatch.gomi") {
		t.Errorf("E0604 span.file = %v, want the stray .gomi", straySpan["file"])
	}
}

// TestCheckEmittedNameCollision verifies the interface side of the
// exported-name rule: a .gomi member whose emitted Go name another
// declaration of the package claims first — `let foo` losing to
// `type Foo` — is E0607 at the declaring package. Without the check
// the value dedups to `Foo1`, which an importing package cannot
// spell (`lib.foo` compiles to `lib.Foo`, the type's name).
func TestCheckEmittedNameCollision(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom":  "package lib\n\ntype Foo = { x: Int }\nlet foo : Foo = { x = 1 }\n",
		"lib/lib.gomi": "package lib\n\ntype Foo = { x: Int }\nlet foo : Foo\n",
	})
	code, out, _ := invoke("check", filepath.Join(dir, "lib"))
	if code != 1 {
		t.Fatalf("exit %d, want 1; stdout=%q", code, out)
	}
	var codes []string
	for _, l := range jsonLines(t, out) {
		c, ok := l["code"].(string)
		if !ok {
			continue // note lines carry no code
		}
		codes = append(codes, c)
		if c == "E0607" {
			d, ok := l["data"].(map[string]any)
			if !ok {
				t.Fatalf("E0607 carries no data: %v", l)
			}
			if d["emitted"] != "Foo" || d["collides_with"] != "Foo" {
				t.Fatalf("E0607 data = %v", d)
			}
		}
	}
	if len(codes) != 1 || codes[0] != "E0607" {
		t.Errorf("diagnostic codes = %v, want [E0607]", codes)
	}
}

// TestCheckInterfaceEquivalentPaths pins the .gom grouping's
// existing normalization: filepath.Dir already Cleans, so
// `pkg/../pkg/a.gom` and `pkg/b.gom` have always named files of one
// package — one group checks the whole implementation against
// p.gomi and the member `h` that no file implements surfaces as
// E0603. This test guards the behavior, not a fix: the grouping
// was never split; the unclean-path bug lived in the .gomi input
// key (see TestCheckUncleanGomiInput).
func TestCheckInterfaceEquivalentPaths(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"pkg/a.gom":  "package p\n\nfn f (x: Int) -> Int = x\n",
		"pkg/b.gom":  "package p\n\nfn g (x: Int) -> Int = x\n",
		"pkg/p.gomi": "package p\n\nfn f (x: Int) -> Int\nfn g (x: Int) -> Int\nfn h (x: Int) -> Int\n",
	})
	// filepath.Join would clean the ".." away — spell the path
	// with an explicit separator instead.
	unclean := filepath.Join(dir, "pkg") + string(filepath.Separator) +
		".." + string(filepath.Separator) + filepath.Join("pkg", "a.gom")
	code, out, _ := invoke("check", unclean, filepath.Join(dir, "pkg", "b.gom"))
	if code != 1 {
		t.Fatalf("exit %d, want 1; stdout=%q", code, out)
	}
	var codes []string
	for _, l := range jsonLines(t, out) {
		if c, ok := l["code"].(string); ok {
			codes = append(codes, c)
		}
	}
	if len(codes) != 1 || codes[0] != "E0603" {
		t.Errorf("diagnostic codes = %v, want [E0603] for the missing member `h`", codes)
	}
}

// TestCheckUncleanGomiInput is the actual unclean-path regression:
// a `.gomi` INPUT spelled `pkg/../pkg/ex.gomi` must still be found
// under the cleaned `want` key — otherwise checkInterfaces misses
// gomiInputs[want], re-reads the file with os.ReadFile, compiles it
// a second time, and appends the same .gomi's diagnostics twice
// (observed: one copy under the input spelling, one under the
// cleaned spelling). The fix stores gomiInputs under
// filepath.Clean keys.
func TestCheckUncleanGomiInput(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"pkg/a.gom":   "package ex\n\nfn f (x: Int) -> Int = x\n",
		"pkg/ex.gomi": "package ex\n\nfn f (x: Int) -> Int\nfn g (x: Nope) -> Int\n",
	})
	// filepath.Join would clean the ".." away — spell the path
	// with an explicit separator instead.
	unclean := filepath.Join(dir, "pkg") + string(filepath.Separator) +
		".." + string(filepath.Separator) + filepath.Join("pkg", "ex.gomi")
	code, out, _ := invoke("check", unclean, filepath.Join(dir, "pkg", "a.gom"))
	if code != 1 {
		t.Fatalf("exit %d, want 1; stdout=%q", code, out)
	}
	var codes []string
	for _, l := range jsonLines(t, out) {
		if c, ok := l["code"].(string); ok {
			codes = append(codes, c)
		}
	}
	// Exactly one diagnostic: the .gomi's own undefined `Nope`,
	// once. A second copy (or an E0601 for the "missing" interface)
	// means the input was not consumed as the package's .gomi.
	if len(codes) != 1 || codes[0] != "E0201" {
		t.Errorf("diagnostic codes = %v, want [E0201] exactly once", codes)
	}
}

func TestCheckWarnsUnknownDirectiveInMainModuleGomi(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"lib/lib.gomi": `package lib

//gom:future fn answer () -> Int
fn answer () -> Int
`,
		"lib/lib.gom": `package lib

fn answer () -> Int = 42
`,
		"main.gom": `package main

import "example.com/m/lib"

fn answer () -> Int = lib.answer ()
`,
	})
	code, out, errout := invoke("check", filepath.Join(dir, "main.gom"), filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q stderr=%q", code, out, errout)
	}
	if !strings.Contains(out, `"directive":"future"`) {
		t.Errorf("main-module .gomi unknown directive warning missing: %q", out)
	}
	if n := strings.Count(out, `"code":"W0004"`); n != 1 {
		t.Errorf("W0004 count = %d, want 1: %q", n, out)
	}
}

func TestCheckWarnsMalformedInterfaceDirectives(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"lib/lib.gomi": `package lib

type Handler = { tag: String }

//gom:role-method fir
@method
fn (h: Handler) fire (n: Int64) -> Int64

//gom:role-method ordinary
fn ordinary () -> Unit

//gom:role-method
@method
fn (h: Handler) missing_name () -> Unit

//gom:noescape answer nope
fn answer () -> Int

//gom:result-notaint answer
fn other () -> Int

//gom:noescape Queue 0
//gom:mutable Queue extra
type Queue a

//gom:allow E0301
//gom:embed hello.txt
//gom:slice-nonmutating xs
fn misplaced () -> Unit

//gom:noescape detached 0

fn detached () -> Unit
`,
		"lib/lib.gom": `package lib

type Handler = { tag: String }

@method
fn (h: Handler) fire (n: Int64) -> Int64 = n

fn ordinary () -> Unit = ()

@method
fn (h: Handler) missing_name () -> Unit = ()

fn answer () -> Int = 42
fn other () -> Int = 42
type Queue a = { x: a }
fn misplaced () -> Unit = ()
fn detached () -> Unit = ()
`,
		"main.gom": `package main

import "example.com/m/lib"

fn answer () -> Int = lib.answer ()
`,
	})
	code, out, errout := invoke("check", filepath.Join(dir, "main.gom"))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q stderr=%q", code, out, errout)
	}
	for code, want := range map[string]int{"W0011": 3, "W0010": 3, "W0009": 5} {
		if n := strings.Count(out, `"code":"`+code+`"`); n != want {
			t.Errorf("%s count = %d, want %d: %q", code, n, want, out)
		}
	}
	for _, want := range []string{`"guard":"fir"`, `"target":"fire"`, `"directive":"noescape"`, `"directive":"result-notaint"`, `"directive":"mutable"`} {
		if !strings.Contains(out, want) {
			t.Errorf("warning output missing %s: %q", want, out)
		}
	}
}

func TestCheckIgnoresUnknownDirectiveInExternalModuleGomi(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mainDir := filepath.Join(root, "main")
	libDir := filepath.Join(root, "lib")
	for _, dir := range []string{mainDir, libDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		filepath.Join(mainDir, "go.mod"): `module example.com/main

go 1.27

require example.com/lib v0.0.0

replace example.com/lib => ../lib
`,
		filepath.Join(mainDir, "main.gom"): `package main

import "example.com/lib"

fn answer () -> Int = lib.answer ()
`,
		filepath.Join(libDir, "go.mod"): "module example.com/lib\n\ngo 1.27\n",
		filepath.Join(libDir, "lib.gomi"): `package lib

//gom:future fn answer () -> Int
fn answer () -> Int

//gom:role-method ordinary
fn ordinary () -> Unit
`,
	}
	for path, body := range files {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	code, out, errout := invoke("check", filepath.Join(mainDir, "main.gom"))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q stderr=%q", code, out, errout)
	}
	if strings.Contains(out, "W0004") {
		t.Errorf("external .gomi unknown directive warned: %q", out)
	}
	if strings.Contains(out, "W0011") {
		t.Errorf("external .gomi metadata warning leaked: %q", out)
	}
}

func TestInfoWarnsMalformedRoleMethodSeed(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Handler = { tag: String }

@method
fn (h: Handler) fire () -> Unit = ()
`,
		"lib/lib.gomi": `package lib

type Handler = { tag: String }

//gom:role-method fir
@method
fn (h: Handler) fire () -> Unit
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"W0011"`) || !strings.Contains(errout, `"guard":"fir"`) {
		t.Errorf("gom info seed did not warn about role-method guard drift: %q", errout)
	}
}

func TestInfoCarriesRoleMethodDirective(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Handler = { tag: String }

@method(ServeHTTP)
fn (h: Handler) serve_http (w: Int) -> Unit = ()
`,
		"lib/lib.gomi": `package lib

type Handler = { tag: String }

//gom:role-method serve_http as fmt.Stringer or a similar role
@method(ServeHTTP)
fn (h: Handler) serve_http (w: Int) -> Unit
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if strings.Contains(errout, "W0011") {
		t.Errorf("valid role-method seed warned: %q", errout)
	}
	b, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(b)
	directive := strings.Index(text, "//gom:role-method serve_http as fmt.Stringer or a similar role")
	method := strings.Index(text, "@method(ServeHTTP)")
	if directive < 0 || method < 0 || directive > method {
		t.Errorf("regenerated draft did not keep role-method before @method:\n%s", text)
	}
}

func TestInfoDoesNotTransplantRoleMethodAcrossPackageBoundary(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Handler = { tag: String }

@method(ServeHTTP)
fn (h: Handler) serve_http (w: Int) -> Unit = ()
`,
		"lib/other.gomi": `package other

type Handler = { tag: String }

//gom:role-method serve_http as fmt.Stringer or a similar role
@method(ServeHTTP)
fn (h: Handler) serve_http (w: Int) -> Unit
`,
	})
	outPath := filepath.Join(dir, "lib", "other.gomi")
	code, out, errout := invoke("info", "-o", outPath, filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info -o other package draft: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("other package output not written: %v", err)
	}
	if strings.Contains(string(b), "//gom:role-method") {
		t.Errorf("draft inherited role-method across a package boundary:\n%s", b)
	}
}

func TestInfoPreservesMalformedKnownDirective(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Handler = { tag: String }

@method
fn (h: Handler) fire () -> Unit = ()
`,
		"lib/lib.gomi": `package lib

//gom:allow W0004
//gom:noescape fire nope

type Handler = { tag: String }

//gom:role-method fir as fmt.Stringer or a similar role
@method
fn (h: Handler) fire () -> Unit
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"W0011"`) || !strings.Contains(errout, `"guard":"fir"`) {
		t.Errorf("gom info seed did not warn about role-method guard drift: %q", errout)
	}
	if !strings.Contains(errout, `"code":"W0009"`) || !strings.Contains(errout, `"directive":"allow"`) {
		t.Errorf("gom info seed did not warn about a wrong-kind directive: %q", errout)
	}
	if !strings.Contains(errout, `"code":"W0010"`) || !strings.Contains(errout, `"directive":"noescape"`) {
		t.Errorf("gom info seed did not warn about a malformed noescape payload: %q", errout)
	}
	b, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(b)
	if !strings.Contains(text, "//gom:noescape fire nope") {
		t.Errorf("regenerated draft dropped a detached malformed noescape directive:\n%s", text)
	}
	directive := strings.Index(text, "//gom:role-method fir as fmt.Stringer or a similar role")
	method := strings.Index(text, "@method")
	if directive < 0 || method < 0 || directive > method {
		t.Errorf("regenerated draft dropped a malformed role-method directive:\n%s", text)
	}
	if strings.Contains(text, "//gom:allow W0004") {
		t.Errorf("regenerated draft preserved a .gom-only directive in the interface:\n%s", text)
	}
}

func TestInfoMalformedMutableDoesNotDuplicateCanonicalCarry(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

type Queue a = | QNil | QCons a (Queue a)

fn use () -> Unit = ()
`,
		"lib/lib.gomi": `package lib

//gom:mutable Queue
fn use () -> Unit

type Queue a
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"W0009"`) {
		t.Fatalf("gom info seed did not warn about the wrong-target mutable directive: %q", errout)
	}
	b, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	if n := strings.Count(string(b), "//gom:mutable Queue"); n != 1 {
		t.Fatalf("regenerated draft carries malformed mutable directive %d times, want only the preserved original:\n%s", n, b)
	}
}

func TestInfoCarriesUnknownDirectivesVerbatim(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn answer () -> Int = 42
`,
		"lib/lib.gomi": `package lib

//gom:future-file metadata

//gom:future-answer 1
fn answer () -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	if !strings.Contains(errout, `"code":"W0004"`) || !strings.Contains(errout, `"directive":"future-file"`) {
		t.Errorf("gom info seed did not warn about an unknown directive: %q", errout)
	}
	b, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(b)
	if !strings.Contains(text, "//gom:future-file metadata") {
		t.Errorf("regenerated draft dropped an unattached unknown directive:\n%s", text)
	}
	unknown := strings.Index(text, "//gom:future-answer 1")
	member := strings.Index(text, "fn answer () -> Int")
	if unknown < 0 || member < 0 || unknown > member {
		t.Errorf("regenerated draft did not keep an attached unknown directive before its member:\n%s", text)
	}
}

func TestInfoKeepsUnknownDirectiveWhenMemberBecomesPrivate(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"lib/lib.gom": `package lib

fn answer () -> Int = 42
`,
		"lib/lib.gomi": `package lib

//gom:future-answer 1
fn answer () -> Int

//gom:private fn answer () -> Int
`,
	})
	code, out, errout := invoke("info", filepath.Join(dir, "lib"))
	if code != 0 {
		t.Fatalf("gom info: exit %d; stderr=%q stdout=%q", code, errout, out)
	}
	b, err := os.ReadFile(filepath.Join(dir, "lib", "lib.gomi"))
	if err != nil {
		t.Fatalf("lib.gomi not written: %v", err)
	}
	text := string(b)
	if !strings.Contains(text, "//gom:future-answer 1") {
		t.Errorf("regenerated draft dropped a hidden member's unknown directive:\n%s", text)
	}
}

// TestCheckGoImportDiagnostics: an unresolved `import go` must carry
// the module context and the conservative next command in the first
// diagnostic line, not only inside the raw `go list` reason. The three
// cases cover the common consumer states without depending on network:
// no requirement, a requirement whose checksum is absent, and a
// package absent from the standard library.
func TestCheckGoImportDiagnostics(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the real go toolchain")
	}
	haveGo(t)
	t.Setenv("GOFLAGS", "-mod=readonly")

	t.Run("missing module", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{"m.gom": `package main

import go "github.com/google/go-github/v93/github"

fn main () -> Unit = ()
`})
		testModule(t, dir)
		code, out, errout := invoke("check", filepath.Join(dir, "m.gom"))
		if errout != "" {
			t.Fatalf("stderr = %q", errout)
		}
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; out=%q", code, out)
		}
		dg := diagnosticOfCode(t, out, "E0203")
		msg, _ := dg["message"].(string)
		for _, want := range []string{"missing module", "run `go get github.com/google/go-github/v93/github` in module m"} {
			if !strings.Contains(msg, want) {
				t.Errorf("message lacks %q: %q", want, msg)
			}
		}
		data, _ := dg["data"].(map[string]any)
		checks := map[string]any{
			"class":         "missing_module",
			"module_root":   dir,
			"module_path":   "m",
			"require_state": "missing",
			"go_sum_state":  "missing",
			"fix_command":   "go get github.com/google/go-github/v93/github",
		}
		for k, want := range checks {
			if data[k] != want {
				t.Errorf("data[%q] = %v, want %v; diagnostic=%v", k, data[k], want, dg)
			}
		}
		if underlying, _ := data["underlying_error"].(string); !strings.Contains(underlying, "cannot find module providing package") {
			t.Errorf("underlying_error = %q", underlying)
		}

		code, out, errout = invoke("check", "-format", "text", filepath.Join(dir, "m.gom"))
		if errout != "" {
			t.Fatalf("text stderr = %q", errout)
		}
		if code != 1 || !strings.Contains(out, "error[E0203]: cannot resolve import \"github.com/google/go-github/v93/github\" (missing module); run `go get github.com/google/go-github/v93/github` in module m") {
			t.Errorf("text output lacks inline remediation (code %d): %q", code, out)
		}
	})

	t.Run("missing go sum", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{"m.gom": `package main

import go "github.com/google/go-github/v93/github"

fn main () -> Unit = ()
`})
		testModule(t, dir)
		gomod := filepath.Join(dir, "go.mod")
		b, err := os.ReadFile(gomod)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(gomod, append(b, []byte("\nrequire github.com/google/go-github/v93 v93.0.0\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errout := invoke("check", filepath.Join(dir, "m.gom"))
		if errout != "" {
			t.Fatalf("stderr = %q", errout)
		}
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; out=%q", code, out)
		}
		dg := diagnosticOfCode(t, out, "E0203")
		msg, _ := dg["message"].(string)
		if !strings.Contains(msg, "missing go.sum entry") || !strings.Contains(msg, "run `go mod download github.com/google/go-github/v93` in module m") {
			t.Errorf("message lacks missing-sum remediation: %q", msg)
		}
		data, _ := dg["data"].(map[string]any)
		if data["class"] != "missing_go_sum" || data["require_state"] != "present" || data["go_sum_state"] != "missing" || data["required_module"] != "github.com/google/go-github/v93" {
			t.Errorf("unexpected data: %v", data)
		}
	})

	t.Run("no such package", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{"m.gom": `package main

import go "net/http/nope"

fn main () -> Unit = ()
`})
		testModule(t, dir)
		code, out, errout := invoke("check", filepath.Join(dir, "m.gom"))
		if errout != "" {
			t.Fatalf("stderr = %q", errout)
		}
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; out=%q", code, out)
		}
		dg := diagnosticOfCode(t, out, "E0203")
		msg, _ := dg["message"].(string)
		if !strings.Contains(msg, "no such package") {
			t.Errorf("message lacks no-such-package class: %q", msg)
		}
		data, _ := dg["data"].(map[string]any)
		if data["class"] != "no_such_package" || data["require_state"] != "not_applicable" || data["go_sum_state"] != "not_applicable" {
			t.Errorf("unexpected data: %v", data)
		}
	})
}

// TestCheckGomImportDiagnostics: an unresolved plain `import` must
// distinguish the Gom loader's own failure states — absent/unreadable
// interface, module graph failure, and no owning module in the graph —
// instead of hiding them inside one opaque reason string.
func TestCheckGomImportDiagnostics(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the real go toolchain")
	}
	haveGo(t)
	t.Setenv("GOFLAGS", "-mod=readonly")

	t.Run("missing gomi", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"main.gom": `package main

import "m/lib"

fn main () -> Unit = ()
`,
			"lib/lib.gom": `package lib

fn answer () -> Int = 42
`,
		})
		testModule(t, dir)
		code, out, errout := invoke("check", filepath.Join(dir, "main.gom"))
		if errout != "" {
			t.Fatalf("stderr = %q", errout)
		}
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; out=%q", code, out)
		}
		dg := diagnosticOfCode(t, out, "E0203")
		msg, _ := dg["message"].(string)
		for _, want := range []string{"missing .gomi interface", "run `gom info lib` in module m"} {
			if !strings.Contains(msg, want) {
				t.Errorf("message lacks %q: %q", want, msg)
			}
		}
		data, _ := dg["data"].(map[string]any)
		checks := map[string]any{
			"class":       "missing_gomi",
			"module_root": dir,
			"module_path": "m",
			"package_dir": filepath.Join(dir, "lib"),
			"fix_command": "gom info lib",
			"go":          false,
			"path":        "m/lib",
		}
		for k, want := range checks {
			if data[k] != want {
				t.Errorf("data[%q] = %v, want %v; diagnostic=%v", k, data[k], want, dg)
			}
		}

		code, out, errout = invoke("check", "-format", "text", filepath.Join(dir, "main.gom"))
		if errout != "" {
			t.Fatalf("text stderr = %q", errout)
		}
		if code != 1 || !strings.Contains(out, "error[E0203]: cannot resolve import \"m/lib\" (missing .gomi interface); run `gom info lib` in module m") {
			t.Errorf("text output lacks inline remediation (code %d): %q", code, out)
		}
	})

	t.Run("unreadable gomi", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"main.gom": `package main

import "m/lib"

fn main () -> Unit = ()
`,
			"lib/lib.gomi/placeholder.txt": "directory in place of the interface",
		})
		testModule(t, dir)
		code, out, errout := invoke("check", filepath.Join(dir, "main.gom"))
		if errout != "" {
			t.Fatalf("stderr = %q", errout)
		}
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; out=%q", code, out)
		}
		dg := diagnosticOfCode(t, out, "E0203")
		msg, _ := dg["message"].(string)
		if !strings.Contains(msg, "unreadable .gomi interface") || !strings.Contains(msg, "make the .gomi interface readable") {
			t.Errorf("message lacks unreadable-interface action: %q", msg)
		}
		data, _ := dg["data"].(map[string]any)
		if data["class"] != "unreadable_gomi" || data["package_dir"] != filepath.Join(dir, "lib") || data["next_action"] != "make the .gomi interface readable" {
			t.Errorf("unexpected data: %v", data)
		}
		if underlying, _ := data["underlying_error"].(string); !strings.Contains(underlying, "lib.gomi") {
			t.Errorf("underlying_error = %q", underlying)
		}
	})

	t.Run("not in module graph", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{"main.gom": `package main

import "example.com/notingraph/shapes"

fn main () -> Unit = ()
`})
		testModule(t, dir)
		code, out, errout := invoke("check", filepath.Join(dir, "main.gom"))
		if errout != "" {
			t.Fatalf("stderr = %q", errout)
		}
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; out=%q", code, out)
		}
		dg := diagnosticOfCode(t, out, "E0203")
		msg, _ := dg["message"].(string)
		if !strings.Contains(msg, "not in module graph") || !strings.Contains(msg, "add the owning module to the build list") {
			t.Errorf("message lacks module-graph action: %q", msg)
		}
		data, _ := dg["data"].(map[string]any)
		if data["class"] != "not_in_module_graph" || data["module_path"] != "m" || data["next_action"] != "add the owning module to the build list (require, replace, or workspace use)" {
			t.Errorf("unexpected data: %v", data)
		}
	})

	t.Run("module graph unavailable", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{"main.gom": `package main

import "example.com/notingraph/shapes"

fn main () -> Unit = ()
`})
		testModule(t, dir)
		gomod := filepath.Join(dir, "go.mod")
		b, err := os.ReadFile(gomod)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(gomod, append(b, []byte("\nrequire bad\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errout := invoke("check", filepath.Join(dir, "main.gom"))
		if errout != "" {
			t.Fatalf("stderr = %q", errout)
		}
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; out=%q", code, out)
		}
		dg := diagnosticOfCode(t, out, "E0203")
		msg, _ := dg["message"].(string)
		if !strings.Contains(msg, "module graph unavailable") || !strings.Contains(msg, "fix the module graph reported by `go list -m`") {
			t.Errorf("message lacks go-list action: %q", msg)
		}
		data, _ := dg["data"].(map[string]any)
		if data["class"] != "module_graph_unavailable" || data["module_path"] != "m" || data["next_action"] != "fix the module graph reported by `go list -m` and retry" {
			t.Errorf("unexpected data: %v", data)
		}
		if underlying, _ := data["underlying_error"].(string); !strings.Contains(underlying, "errors parsing go.mod") {
			t.Errorf("underlying_error = %q", underlying)
		}
	})

	t.Run("no go module", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{"main.gom": `package main

import "example.com/notingraph/shapes"

fn main () -> Unit = ()
`})
		code, out, errout := invoke("check", filepath.Join(dir, "main.gom"))
		if errout != "" {
			t.Fatalf("stderr = %q", errout)
		}
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; out=%q", code, out)
		}
		dg := diagnosticOfCode(t, out, "E0203")
		msg, _ := dg["message"].(string)
		if !strings.Contains(msg, "no Go module found") || !strings.Contains(msg, "run `gom init` at the intended module root") {
			t.Errorf("message lacks module initialization action: %q", msg)
		}
		data, _ := dg["data"].(map[string]any)
		if data["class"] != "no_go_module" || data["next_action"] != "run `gom init` at the intended module root" {
			t.Errorf("unexpected data: %v", data)
		}
	})
}

func diagnosticOfCode(t *testing.T, out string, code string) map[string]any {
	t.Helper()
	for _, line := range jsonLines(t, out) {
		if line["kind"] == "diagnostic" && line["code"] == code {
			return line
		}
	}
	t.Fatalf("no %s diagnostic: %s", code, out)
	return nil
}

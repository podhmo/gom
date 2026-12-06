package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeInspectProbe(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	src := `package main

fn main () -> Unit = ignore (add 1 2)
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	helper := `package main

/// Add two numbers.
fn add (x: Int) (y: Int) -> Int = x + y
`
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "helper.gom"), []byte(helper), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestInspectHoverAndPeekDef(t *testing.T) {
	path := writeInspectProbe(t)
	loc := path + ":3:30"

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var hover map[string]any
	if err := json.Unmarshal([]byte(out), &hover); err != nil {
		t.Fatalf("hover JSON: %v\n%s", err, out)
	}
	if hover["found"] != true || hover["type"] != "Int -> Int -> Int" || hover["doc"] != "Add two numbers." {
		t.Fatalf("hover = %#v", hover)
	}
	sym := hover["symbol"].(map[string]any)
	if sym["name"] != "add" || sym["kind"] != "func" {
		t.Fatalf("symbol = %#v", sym)
	}
	def := sym["definition"].(map[string]any)
	start := def["start"].(map[string]any)
	if start["line"] != float64(4) || start["col"] != float64(4) {
		t.Fatalf("definition start = %#v", start)
	}

	code, out, errout = invoke("inspect", "peek-def", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("peek-def = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var peek map[string]any
	if err := json.Unmarshal([]byte(out), &peek); err != nil {
		t.Fatalf("peek-def JSON: %v\n%s", err, out)
	}
	if peek["found"] != true || peek["symbol"].(map[string]any)["definition"] == nil {
		t.Fatalf("peek-def = %#v", peek)
	}
}

func TestInspectHoverModuleQualifierOmitsType(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	src := `package main

import go "fmt"

fn main () -> Unit = ignore fmt.Println "hi"
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	// line 5: `fn main () -> Unit = ignore fmt.Println "hi"` — `fmt` starts at col 31
	code, out, errout := invoke("inspect", "hover", "--loc", path+":5:30", "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover module qualifier = code %d stderr %q; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover module qualifier JSON: %v\n%s", err, out)
	}
	if got["found"] != true {
		t.Fatalf("found = %#v", got)
	}
	if typ, ok := got["type"]; ok {
		t.Fatalf("module qualifier hover must omit type, got %v", typ)
	}
	sym, ok := got["symbol"].(map[string]any)
	if !ok || sym["kind"] != "module" || sym["name"] != "fmt" {
		t.Fatalf("symbol = %#v", got["symbol"])
	}
}

func TestInspectHoverDefinitionPosition(t *testing.T) {
	path := writeInspectProbe(t)
	helper := filepath.Join(filepath.Dir(path), "helper.gom")
	code, out, errout := invoke("inspect", "hover", "--loc", helper+":4:4", "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover definition = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover definition JSON: %v\n%s", err, out)
	}
	if got["found"] != true || got["type"] != "Int -> Int -> Int" || got["doc"] != "Add two numbers." {
		t.Fatalf("hover definition = %#v", got)
	}
}

func TestInspectTypeAndConstructorDeclarationNames(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	src := `package main

/// Shape docs.
type Shape =
  | Circle Int

fn main () -> Unit = ()
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		loc  string
		kind string
		sym  string
	}{
		{name: "type", loc: path + ":4:6", kind: "type", sym: "Shape"},
		{name: "constructor", loc: path + ":5:5", kind: "ctor", sym: "Circle"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errout := invoke("inspect", "peek-def", "--loc", tc.loc, "--json")
			if code != 0 || errout != "" {
				t.Fatalf("peek-def declaration = code %d stderr %q, want success; out=%s", code, errout, out)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("declaration JSON: %v\n%s", err, out)
			}
			if got["found"] != true {
				t.Fatalf("declaration hit missing: %#v", got)
			}
			if tc.kind == "ctor" && got["type"] != "Int -> Shape" {
				t.Fatalf("constructor declaration type = %#v, want Int -> Shape (full %#v)", got["type"], got)
			}
			sym, ok := got["symbol"].(map[string]any)
			if !ok || sym["kind"] != tc.kind || sym["name"] != tc.sym {
				t.Fatalf("symbol = %#v, want %s %s (full %#v)", sym, tc.kind, tc.sym, got)
			}
			def, ok := sym["definition"].(map[string]any)
			if !ok || def["file"] != path {
				t.Fatalf("definition = %#v, want declaration in %s", sym["definition"], path)
			}
		})
	}
}

func TestInspectBatchRepeatedLocs(t *testing.T) {
	path := writeInspectProbe(t)
	helper := filepath.Join(filepath.Dir(path), "helper.gom")
	useLoc := path + ":3:30"
	declLoc := helper + ":4:4"

	code, out, errout := invoke("inspect", "hover", "--loc", useLoc, "--loc", declLoc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("batch hover = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("batch output lines = %d, want 2:\n%s", len(lines), out)
	}
	var first, second map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("first batch JSON: %v\n%s", err, lines[0])
	}
	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatalf("second batch JSON: %v\n%s", err, lines[1])
	}
	if first["found"] != true || first["type"] != "Int -> Int -> Int" {
		t.Fatalf("first batch response = %#v", first)
	}
	if second["found"] != true || second["type"] != "Int -> Int -> Int" {
		t.Fatalf("second batch response = %#v", second)
	}
	loc := second["loc"].(map[string]any)
	if loc["file"] != helper || loc["line"] != float64(4) || loc["col"] != float64(4) {
		t.Fatalf("second loc = %#v, want %s:4:4", loc, helper)
	}
}

func TestInspectBatchPartialMissOutputsEveryPosition(t *testing.T) {
	path := writeInspectProbe(t)
	code, out, errout := invoke("inspect", "hover", "--loc", path+":2:1", "--loc", path+":3:30", "--json")
	if code != 1 || errout != "" {
		t.Fatalf("partial batch hover = code %d stderr %q, want exit 1; out=%s", code, errout, out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("partial batch output lines = %d, want 2:\n%s", len(lines), out)
	}
	var miss, hit map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &miss); err != nil {
		t.Fatalf("miss JSON: %v", err)
	}
	if err := json.Unmarshal([]byte(lines[1]), &hit); err != nil {
		t.Fatalf("hit JSON: %v", err)
	}
	if miss["found"] != false || hit["found"] != true {
		t.Fatalf("partial batch results = %#v / %#v", miss, hit)
	}
}

func TestInspectBatchAcceptsMixedRelativeAndAbsolutePaths(t *testing.T) {
	path := writeInspectProbe(t)
	helper := filepath.Join(filepath.Dir(path), "helper.gom")
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relMain, err := filepath.Rel(wd, path)
	if err != nil {
		t.Fatal(err)
	}

	code, out, errout := invoke("inspect", "hover", "--loc", relMain+":3:30", "--loc", helper+":4:4", "--json")
	if code != 0 || errout != "" {
		t.Fatalf("mixed-path batch = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	if len(strings.Split(strings.TrimSpace(out), "\n")) != 2 {
		t.Fatalf("mixed-path batch output lines wrong:\n%s", out)
	}
}

func TestInspectBatchAcceptsSymlinkedDirectoryAlias(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"go.mod":       "module example.com/alias\n\ngo 1.27\n",
		"pkg/main.gom": "package main\n\nfn value () -> Int = 1\n",
	})
	realMain := filepath.Join(dir, "pkg", "main.gom")
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink(filepath.Dir(realMain), alias); err != nil {
		t.Fatal(err)
	}
	aliasMain := filepath.Join(alias, "main.gom")

	code, out, errout := invoke("inspect", "hover", "--loc", realMain+":3:4", "--loc", aliasMain+":3:4", "--json")
	if code != 0 || strings.TrimSpace(errout) != "" {
		t.Fatalf("directory-alias batch = code %d stdout %q stderr %q", code, out, errout)
	}
	var rows []inspectResponse
	if err := json.Unmarshal([]byte("["+strings.ReplaceAll(strings.TrimSpace(out), "\n", ",")+"]"), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || !rows[1].Found || rows[1].Loc.File != aliasMain {
		t.Fatalf("unexpected rows: %#v", rows)
	}
}

func TestInspectBatchAcceptsSymlinkedModuleRootAlias(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"real/go.mod":       "module example.com/rootalias\n\ngo 1.27\n",
		"real/pkg/main.gom": "package main\n\nfn value () -> Int = 1\n",
	})
	realMain := filepath.Join(dir, "real", "pkg", "main.gom")
	aliasMain := filepath.Join(dir, "alias", "pkg", "main.gom")
	if err := os.Symlink(filepath.Join(dir, "real"), filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}

	code, out, errout := invoke("inspect", "hover", "--loc", realMain+":3:4", "--loc", aliasMain+":3:4", "--json")
	if code != 0 || strings.TrimSpace(errout) != "" {
		t.Fatalf("module-root alias batch = code %d stdout %q stderr %q", code, out, errout)
	}
}

func TestInspectBatchRejectsModuleAliasFromAnotherWorkspace(t *testing.T) {
	t.Setenv("GOWORK", "")
	dir := writeFiles(t, map[string]string{
		"ws1/go.work":           "go 1.27\n\nuse ./real\n",
		"ws1/real/go.mod":       "module example.com/wsalias\n\ngo 1.27\n",
		"ws1/real/pkg/main.gom": "package main\n\nfn value () -> Int = 1\n",
		"ws2/go.work":           "go 1.27\n\nuse ./alias\n",
	})
	realMain := filepath.Join(dir, "ws1", "real", "pkg", "main.gom")
	alias := filepath.Join(dir, "ws2", "alias")
	if err := os.Symlink(filepath.Join(dir, "ws1", "real"), alias); err != nil {
		t.Fatal(err)
	}

	code, out, errout := invoke("inspect", "hover", "--loc", realMain+":3:4", "--loc", filepath.Join(alias, "pkg", "main.gom")+":3:4", "--json")
	if code != 2 || out != "" || !strings.Contains(errout, "not in the package unit") {
		t.Fatalf("cross-workspace alias batch = code %d stdout %q stderr %q", code, out, errout)
	}
}

func TestInspectBatchRejectsDirectoryAliasOutsideTargetModule(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"mod/go.mod":       "module example.com/one\n\ngo 1.27\n",
		"mod/pkg/main.gom": "package main\n\nfn value () -> Int = 1\n",
		"other/go.mod":     "module example.com/two\n\ngo 1.27\n",
	})
	realMain := filepath.Join(dir, "mod", "pkg", "main.gom")
	alias := filepath.Join(dir, "other", "alias")
	if err := os.Symlink(filepath.Dir(realMain), alias); err != nil {
		t.Fatal(err)
	}

	code, out, errout := invoke("inspect", "hover", "--loc", realMain+":3:4", "--loc", filepath.Join(alias, "main.gom")+":3:4", "--json")
	if code != 2 || out != "" || !strings.Contains(errout, "not in the package unit") {
		t.Fatalf("cross-module directory-alias batch = code %d stdout %q stderr %q", code, out, errout)
	}
}

func TestInspectBatchResolvesDotDotAfterSymlinks(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"go.mod":         "module example.com/dotdot\n\ngo 1.27\n",
		"main.gom":       "package main\n\nfn value () -> Int = 1\n",
		"other/main.gom": "package other\n\nfn value () -> Int = 2\n",
	})
	if err := os.Mkdir(filepath.Join(dir, "other", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "other", "sub"), filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	realMain := filepath.Join(dir, "main.gom")
	throughLink := filepath.Join(dir, "link") + "/../main.gom"

	code, out, errout := invoke("inspect", "hover", "--loc", realMain+":3:4", "--loc", throughLink+":3:4", "--json")
	if code != 2 || out != "" || !strings.Contains(errout, "not in the package unit") {
		t.Fatalf("symlink dotdot batch = code %d stdout %q stderr %q", code, out, errout)
	}
}

func TestInspectBatchRejectsSymlinkedFileFromAnotherPackage(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"one/main.gom": "package one\n\nfn value () -> Int = 1\n",
		"two/go.mod":   "module example.com/two\n\ngo 1.27\n",
	})
	one := filepath.Join(dir, "one", "main.gom")
	two := filepath.Join(dir, "two", "main.gom")
	if err := os.Symlink(one, two); err != nil {
		t.Fatal(err)
	}

	code, out, errout := invoke("inspect", "hover", "--loc", one+":3:4", "--loc", two+":3:4", "--json")
	if code != 2 || out != "" || !strings.Contains(errout, "not in the package unit") {
		t.Fatalf("symlinked cross-package batch = code %d stdout %q stderr %q", code, out, errout)
	}
}

func TestInspectBatchRejectsPositionOutsidePackageUnit(t *testing.T) {
	path := writeInspectProbe(t)
	otherDir := t.TempDir()
	other := filepath.Join(otherDir, "other.gom")
	if err := os.WriteFile(other, []byte("package main\n\nfn main () -> Unit = ()\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("inspect", "hover", "--loc", path+":3:30", "--loc", other+":3:1", "--json")
	if code != 2 || out != "" || !strings.Contains(errout, "not in the package unit") {
		t.Fatalf("outside-unit batch = code %d stdout %q stderr %q", code, out, errout)
	}
}

func TestInspectPositionOutsideFile(t *testing.T) {
	path := writeInspectProbe(t)
	code, _, errout := invoke("inspect", "hover", "--loc", path+":99:1", "--json")
	if code != 2 || errout == "" {
		t.Fatalf("outside position = code %d stderr %q", code, errout)
	}
}

func TestInspectHoverDependencyGomiDefinition(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"dep/dep.gomi": `package dep

fn add (x: Int) (y: Int) -> Int
`,
		"app/go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v0.0.0\n\tgithub.com/podhmo/gom v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"app/main.gom": `package main

import dep "example.com/dep"

fn main () -> Unit = ignore (dep.add 1 2)
`,
	})
	loc := filepath.Join(dir, "app", "main.gom") + ":5:34"

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover JSON: %v\n%s", err, out)
	}
	def := got["symbol"].(map[string]any)["definition"].(map[string]any)
	if def["file"] != filepath.Join(dir, "dep", "dep.gomi") {
		t.Fatalf("definition = %#v", def)
	}
	start := def["start"].(map[string]any)
	if start["line"] != float64(3) || start["col"] != float64(4) {
		t.Fatalf("definition start = %#v", start)
	}
}
func TestInspectHoverDependencyImplementationJump(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"dep/dep.gomi": `package dep

fn add (x: Int) (y: Int) -> Int

type Shape =
  | Circle (r: Float)
  | Empty
`,
		"dep/dep.gom": `package dep

/// Add two numbers.
fn add (x: Int) (y: Int) -> Int = x + y

type Shape =
  | Circle (r: Float)
  | Empty
`,
		"app/go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v0.0.0\n\tgithub.com/podhmo/gom v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"app/main.gom": `package main

import dep "example.com/dep"

fn main () -> Unit = {
  ignore (dep.add 1 2)
  ignore dep.Circle
}
`,
	})
	depGom := filepath.Join(dir, "dep", "dep.gom")
	mainLoc := filepath.Join(dir, "app", "main.gom")

	code, out, errout := invoke("inspect", "hover", "--loc", mainLoc+":6:16", "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover fn = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover fn JSON: %v\n%s", err, out)
	}
	def := got["symbol"].(map[string]any)["definition"].(map[string]any)
	if def["file"] != depGom {
		t.Fatalf("fn definition file = %#v, want implementation %s", def, depGom)
	}
	start := def["start"].(map[string]any)
	if start["line"] != float64(4) || start["col"] != float64(4) {
		t.Fatalf("fn definition start = %#v", start)
	}
	if got["doc"] != "Add two numbers." {
		t.Fatalf("fn doc = %#v", got["doc"])
	}

	code, out, errout = invoke("inspect", "hover", "--loc", mainLoc+":7:16", "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover ctor = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover ctor JSON: %v\n%s", err, out)
	}
	def = got["symbol"].(map[string]any)["definition"].(map[string]any)
	if def["file"] != depGom {
		t.Fatalf("ctor definition file = %#v, want implementation %s", def, depGom)
	}
	start = def["start"].(map[string]any)
	if start["line"] != float64(7) {
		t.Fatalf("ctor definition start = %#v (want line 7, the Circle variant in dep.gom)", start)
	}
}

func TestInspectHoverBuiltinImplementationJumpIsCwdIndependent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	line := `fn main () -> Unit = ignore (List.length [1])`
	src := "package main\n\n" + line + "\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	col := strings.Index(line, "length") + 1
	loc := fmt.Sprintf("%s:3:%d", path, col)

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover builtin = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover builtin JSON: %v\n%s", err, out)
	}
	def := got["symbol"].(map[string]any)["definition"].(map[string]any)
	if def["file"] != "stdlib/list/list.gom" {
		t.Fatalf("builtin definition file = %#v, want embedded stdlib/list/list.gom", def)
	}
	start := def["start"].(map[string]any)
	if start["line"] != float64(34) || start["col"] != float64(4) {
		t.Fatalf("builtin definition start = %#v, want list.gom line 34 col 4", start)
	}
}

func TestInspectHoverGeneralizedLetImplementationJump(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"dep/dep.gomi": `package dep

fn twice (f: a -> a) (x: a) -> a
`,
		"dep/dep.gom": `package dep

/// Apply f twice.
let twice = fn f x -> f (f x)
`,
		"app/go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v0.0.0\n\tgithub.com/podhmo/gom v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"app/main.gom": `package main

import dep "example.com/dep"

fn main () -> Unit = ignore (dep.twice (fn n -> n + 1) 0)
`,
	})
	mainLoc := filepath.Join(dir, "app", "main.gom")
	line := `fn main () -> Unit = ignore (dep.twice (fn n -> n + 1) 0)`
	col := strings.Index(line, "twice") + 1
	loc := fmt.Sprintf("%s:5:%d", mainLoc, col)

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover generalized let = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover generalized let JSON: %v\n%s", err, out)
	}
	def := got["symbol"].(map[string]any)["definition"].(map[string]any)
	if def["file"] != filepath.Join(dir, "dep", "dep.gom") {
		t.Fatalf("generalized let definition file = %#v, want implementation dep.gom", def)
	}
	start := def["start"].(map[string]any)
	if start["line"] != float64(4) || start["col"] != float64(5) {
		t.Fatalf("generalized let definition start = %#v, want line 4 col 5", start)
	}
	if got["doc"] != "Apply f twice." {
		t.Fatalf("generalized let doc = %#v", got["doc"])
	}
}

func TestInspectHoverTypeAnnotationAndCtorPatternHits(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"dep/dep.gomi": `package dep

type Shape =
  | Circle (r: Float)
`,
		"dep/dep.gom": `package dep

/// A shape.
type Shape =
  | Circle (r: Float)
`,
		"app/go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v0.0.0\n\tgithub.com/podhmo/gom v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"app/main.gom": `package main

import dep "example.com/dep"

fn describe (s: dep.Shape) -> String = match s {
  dep.Circle r -> "circle"
}

fn main () -> Unit = ignore (describe (dep.Circle 1.0))
`,
	})
	mainLoc := filepath.Join(dir, "app", "main.gom")
	depGom := filepath.Join(dir, "dep", "dep.gom")

	inspect := func(lineText string, line int, token string) map[string]any {
		t.Helper()
		col := strings.Index(lineText, token) + 1
		loc := fmt.Sprintf("%s:%d:%d", mainLoc, line, col)
		code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
		if code != 0 || errout != "" {
			t.Fatalf("hover %s = code %d stderr %q, want success; out=%s", loc, code, errout, out)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("hover %s JSON: %v\n%s", loc, err, out)
		}
		return got
	}

	typeLine := `fn describe (s: dep.Shape) -> String = match s {`
	got := inspect(typeLine, 5, "Shape")
	if got["found"] != true || got["type"] != "example.com/dep.Shape" {
		t.Fatalf("type annotation hover = %#v", got)
	}
	sym := got["symbol"].(map[string]any)
	if sym["kind"] != "type" || sym["name"] != "Shape" {
		t.Fatalf("type annotation symbol = %#v", sym)
	}
	def := sym["definition"].(map[string]any)
	if def["file"] != depGom {
		t.Fatalf("type annotation definition file = %#v, want implementation %s", def, depGom)
	}

	ctorLine := `  dep.Circle r -> "circle"`
	got = inspect(ctorLine, 6, "Circle")
	if got["found"] != true {
		t.Fatalf("ctor pattern hover = %#v", got)
	}
	sym = got["symbol"].(map[string]any)
	if sym["kind"] != "ctor" || sym["name"] != "Circle" {
		t.Fatalf("ctor pattern symbol = %#v", sym)
	}
	def = sym["definition"].(map[string]any)
	if def["file"] != depGom {
		t.Fatalf("ctor pattern definition file = %#v, want implementation %s", def, depGom)
	}
	span := got["span"].(map[string]any)
	start := span["start"].(map[string]any)
	if start["line"] != float64(6) || start["col"] != float64(3) {
		t.Fatalf("ctor pattern span start = %#v, want line 6 col 3", start)
	}
}

func TestInspectHoverNestedTypePrefixedRecordLit(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"dep/dep.gomi": `package dep

type Config = { scan_comments: Bool }

fn wrap (c: Config) -> Config
`,
		"dep/dep.gom": `package dep

type Config = { scan_comments: Bool }

fn wrap (c: Config) -> Config = c
`,
		"app/go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v0.0.0\n\tgithub.com/podhmo/gom v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"app/main.gom": `package main

import dep "example.com/dep"

fn main () -> Unit =
  ignore (dep.wrap (dep.Config { scan_comments = true }))
`,
	})
	mainLoc := filepath.Join(dir, "app", "main.gom")
	line := `  ignore (dep.wrap (dep.Config { scan_comments = true }))`
	col := strings.Index(line, "Config") + 1
	loc := fmt.Sprintf("%s:6:%d", mainLoc, col)

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover type-prefixed record lit = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover JSON: %v\n%s", err, out)
	}
	sym, ok := got["symbol"].(map[string]any)
	if !ok || sym["kind"] != "type" || sym["name"] != "Config" {
		t.Fatalf("symbol = %#v, want type Config (full response %#v)", got["symbol"], got)
	}
	def, ok := sym["definition"].(map[string]any)
	if !ok {
		t.Fatalf("definition missing in %#v", sym)
	}
	if def["file"] != filepath.Join(dir, "dep", "dep.gom") {
		t.Fatalf("definition file = %#v, want implementation dep.gom", def)
	}
	span := got["span"].(map[string]any)
	start := span["start"].(map[string]any)
	if start["line"] != float64(6) || start["col"] != float64(col) {
		t.Fatalf("hit span start = %#v, want the type prefix at line 6 col %d", start, col)
	}

	code, out, errout = invoke("inspect", "peek-def", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("peek-def type-prefixed record lit = code %d stderr %q, want success; out=%s", code, errout, out)
	}
}

func TestInspectHoverBuiltinOptionConstructorDefinition(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	line := `fn main () -> Unit = ignore (Some 1)`
	src := "package main\n\n" + line + "\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	col := strings.Index(line, "Some") + 1
	loc := fmt.Sprintf("%s:3:%d", path, col)

	code, out, errout := invoke("inspect", "peek-def", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("peek-def Some = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("peek-def Some JSON: %v\n%s", err, out)
	}
	sym := got["symbol"].(map[string]any)
	if sym["kind"] != "ctor" || sym["name"] != "Some" {
		t.Fatalf("symbol = %#v", sym)
	}
	def := sym["definition"].(map[string]any)
	if def["file"] != "stdlib/prelude.gom" {
		t.Fatalf("Some definition file = %#v, want embedded stdlib/prelude.gom", def)
	}
	if got["doc"] == "" {
		t.Fatalf("Some doc empty in %#v", got)
	}
}

func TestInspectHoverRecordLitFieldName(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"dep/dep.gomi": `package dep

type ScanOptions = { scan_comments: Bool, count: Int }

fn scan (opts: ScanOptions) -> Unit
`,
		"dep/dep.gom": `package dep

// ScanOptions carries the scan configuration.
type ScanOptions = { scan_comments: Bool, count: Int }

fn scan (opts: ScanOptions) -> Unit = ()
`,
		"app/go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v0.0.0\n\tgithub.com/podhmo/gom v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"app/main.gom": `package main

import dep "example.com/dep"

fn main () -> Unit =
  dep.scan (dep.ScanOptions { scan_comments = true, count = 3 })
`,
	})
	mainLoc := filepath.Join(dir, "app", "main.gom")
	line := `  dep.scan (dep.ScanOptions { scan_comments = true, count = 3 })`
	col := strings.Index(line, "scan_comments") + 1
	loc := fmt.Sprintf("%s:6:%d", mainLoc, col)

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover field = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover field JSON: %v\n%s", err, out)
	}
	sym, ok := got["symbol"].(map[string]any)
	if !ok || sym["kind"] != "field" || sym["name"] != "scan_comments" {
		t.Fatalf("symbol = %#v, want field scan_comments (full response %#v)", got["symbol"], got)
	}
	if got["type"] != "Bool" {
		t.Fatalf("field type = %#v, want Bool", got["type"])
	}
	span := got["span"].(map[string]any)
	start := span["start"].(map[string]any)
	if start["line"] != float64(6) || start["col"] != float64(col) {
		t.Fatalf("hit span start = %#v, want the field name at line 6 col %d", start, col)
	}
	def, ok := sym["definition"].(map[string]any)
	if !ok {
		t.Fatalf("field definition missing in %#v", sym)
	}
	if def["file"] != filepath.Join(dir, "dep", "dep.gom") {
		t.Fatalf("field definition file = %#v, want implementation dep.gom", def)
	}
	defStart := def["start"].(map[string]any)
	if defStart["line"] != float64(4) {
		t.Fatalf("field definition start = %#v, want line 4 (the ScanOptions decl in dep.gom)", defStart)
	}

	code, out, errout = invoke("inspect", "peek-def", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("peek-def field = code %d stderr %q, want success; out=%s", code, errout, out)
	}
}

func TestInspectHoverRecordLitPunnedFieldStaysVariable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	src := `package main

type Config = { scan_comments: Bool }

fn main () -> Unit = {
  let scan_comments = true
  ignore (Config { scan_comments, })
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	// line 7: `  ignore (Config { scan_comments, })` — the pun is a
	// variable reference, not a field-name occurrence.
	col := strings.Index("  ignore (Config { scan_comments, })", "scan_comments") + 1
	loc := fmt.Sprintf("%s:7:%d", path, col)

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover pun = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover pun JSON: %v\n%s", err, out)
	}
	sym, ok := got["symbol"].(map[string]any)
	if !ok || sym["kind"] != "var" || sym["name"] != "scan_comments" {
		t.Fatalf("symbol = %#v, want the local variable (full response %#v)", got["symbol"], got)
	}
}

func TestInspectHoverRecordPatternFieldName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	src := `package main

type Config = { scan_comments: Bool, count: Int }

fn describe (c: Config) -> Bool = match c {
  { scan_comments = sc, .. } -> sc
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	col := strings.Index("  { scan_comments = sc, .. } -> sc", "scan_comments") + 1
	loc := fmt.Sprintf("%s:6:%d", path, col)

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover pattern field = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover pattern field JSON: %v\n%s", err, out)
	}
	sym, ok := got["symbol"].(map[string]any)
	if !ok || sym["kind"] != "field" || sym["name"] != "scan_comments" {
		t.Fatalf("symbol = %#v, want field scan_comments (full response %#v)", got["symbol"], got)
	}
	def, ok := sym["definition"].(map[string]any)
	if !ok {
		t.Fatalf("field definition missing in %#v", sym)
	}
	start := def["start"].(map[string]any)
	if start["line"] != float64(3) {
		t.Fatalf("field definition start = %#v, want line 3 (the Config decl)", start)
	}
}

func TestInspectHoverBuiltinTypeDoc(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	src := `package main

fn f (x: Int) -> List Int = [x]

fn main () -> Unit = ignore (f 1)
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	line := `fn f (x: Int) -> List Int = [x]`

	hover := func(token string, wantDoc string) {
		t.Helper()
		col := strings.Index(line, token) + 1
		loc := fmt.Sprintf("%s:3:%d", path, col)
		code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
		if code != 0 || errout != "" {
			t.Fatalf("hover %s = code %d stderr %q, want success; out=%s", token, code, errout, out)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("hover %s JSON: %v\n%s", token, err, out)
		}
		doc, _ := got["doc"].(string)
		if !strings.Contains(doc, wantDoc) {
			t.Fatalf("%s doc = %q, want substring %q (full response %#v)", token, doc, wantDoc, got)
		}
		if sym, ok := got["symbol"].(map[string]any); !ok || sym["kind"] != "type" {
			t.Fatalf("%s symbol = %#v, want type hit", token, got["symbol"])
		}
	}
	hover("Int", "64-bit signed integer")
	hover("List", "Immutable list")

	col := strings.Index(line, "Int") + 1
	loc := fmt.Sprintf("%s:3:%d", path, col)
	code, _, _ := invoke("inspect", "peek-def", "--loc", loc, "--json")
	if code == 0 {
		t.Fatalf("peek-def Int succeeded; builtin types have no declaration target")
	}
}

func TestInspectHoverQualifiedBuiltinTypeDoc(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	src := `package main

fn use (s: Go.Slice Int) (m: Go.Map String Int) (a: Go.Any) (f: Go.Func1 Int Int) -> Int = 0

fn main () -> Unit = ()
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	line := `fn use (s: Go.Slice Int) (m: Go.Map String Int) (a: Go.Any) (f: Go.Func1 Int Int) -> Int = 0`

	hover := func(token string, wantDoc string) {
		t.Helper()
		col := strings.Index(line, token) + len("Go.") + 1
		loc := fmt.Sprintf("%s:3:%d", path, col)
		code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
		if code != 0 || errout != "" {
			t.Fatalf("hover %s = code %d stderr %q, want success; out=%s", token, code, errout, out)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("hover %s JSON: %v\n%s", token, err, out)
		}
		doc, _ := got["doc"].(string)
		if !strings.Contains(doc, wantDoc) {
			t.Fatalf("%s doc = %q, want substring %q (full response %#v)", token, doc, wantDoc, got)
		}
	}
	hover("Go.Slice", "Go slice view")
	hover("Go.Map", "opaque Go map")
	hover("Go.Any", "Go any")
	hover("Go.Func1", "raw Go function value")
}

func TestInspectHoverShadowedBuiltinTypeHasNoBuiltinDoc(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.gom")
	src := `package main

type Int = | IntC

fn f (x: Int) -> Int = x
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	loc := fmt.Sprintf("%s:5:10", path)
	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover shadowed Int = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover shadowed Int JSON: %v\n%s", err, out)
	}
	if doc, _ := got["doc"].(string); strings.Contains(doc, "64-bit signed integer") {
		t.Fatalf("shadowed Int got builtin doc %q (full response %#v)", doc, got)
	}
	sym, ok := got["symbol"].(map[string]any)
	if !ok || sym["definition"] == nil {
		t.Fatalf("shadowed Int should keep its local definition: %#v", got["symbol"])
	}
}

func TestInspectHoverImportedFieldUsesOwnerForImplementationJump(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"dep/dep.gomi": `package dep

type KeyValueExpr = { key: String, value: String }

type MapType = { key: String, value: String }

type Box = | Box (value: String)

type OtherBox = | OtherBox (value: String)

fn wrap (kv: KeyValueExpr) -> KeyValueExpr
`,
		"dep/dep.gom": `package dep

type KeyValueExpr = { key: String, value: String }

type MapType = { key: String, value: String }

type Box = | Box (value: String)

type OtherBox = | OtherBox (value: String)

fn wrap (kv: KeyValueExpr) -> KeyValueExpr = kv
`,
		"app/go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v0.0.0\n\tgithub.com/podhmo/gom v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"app/main.gom": `package main

import dep "example.com/dep"

fn unbox (x: dep.Box) -> String = match x {
  dep.Box { value = v } -> v
}

fn main () -> Unit =
  ignore (dep.wrap (dep.KeyValueExpr { key = "k", value = "v" }))
`,
	})
	mainLoc := filepath.Join(dir, "app", "main.gom")
	line := `  ignore (dep.wrap (dep.KeyValueExpr { key = "k", value = "v" }))`
	col := strings.Index(line, "value") + 1
	loc := fmt.Sprintf("%s:10:%d", mainLoc, col)

	code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover owner-disambiguated field = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover owner-disambiguated field JSON: %v\n%s", err, out)
	}
	sym, ok := got["symbol"].(map[string]any)
	if !ok || sym["kind"] != "field" || sym["name"] != "value" {
		t.Fatalf("symbol = %#v, want field value (full response %#v)", got["symbol"], got)
	}
	def, ok := sym["definition"].(map[string]any)
	if !ok {
		t.Fatalf("field definition missing in %#v", sym)
	}
	if def["file"] != filepath.Join(dir, "dep", "dep.gom") {
		t.Fatalf("field definition file = %#v, want implementation dep.gom despite the ambiguous field name", def)
	}
	start := def["start"].(map[string]any)
	if start["line"] != float64(3) {
		t.Fatalf("field definition start = %#v, want line 3 (KeyValueExpr, not MapType)", start)
	}

	ctorLine := `  dep.Box { value = v } -> v`
	col = strings.Index(ctorLine, "value") + 1
	loc = fmt.Sprintf("%s:6:%d", mainLoc, col)
	code, out, errout = invoke("inspect", "hover", "--loc", loc, "--json")
	if code != 0 || errout != "" {
		t.Fatalf("hover owner-disambiguated ctor payload = code %d stderr %q, want success; out=%s", code, errout, out)
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("hover owner-disambiguated ctor payload JSON: %v\n%s", err, out)
	}
	sym, ok = got["symbol"].(map[string]any)
	if !ok || sym["kind"] != "field" || sym["name"] != "value" {
		t.Fatalf("ctor payload symbol = %#v, want field value (full response %#v)", got["symbol"], got)
	}
	def, ok = sym["definition"].(map[string]any)
	if !ok || def["file"] != filepath.Join(dir, "dep", "dep.gom") {
		t.Fatalf("ctor payload definition = %#v, want implementation dep.gom", sym)
	}
}

func TestInspectHoverImportedVariantPayloadUsesCtorIdentityForImplementationJump(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeFiles(t, map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n\nrequire github.com/podhmo/gom v0.0.0\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"dep/dep.gomi": `package dep

type Expr =
  | Binary (x: Expr) (op: String) (y: Expr)
  | Unary (x: Expr) (op: String)
`,
		"dep/dep.gom": `package dep

type Expr =
  | Binary (x: Expr) (op: String) (y: Expr)
  | Unary (x: Expr) (op: String)
`,
		"app/go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v0.0.0\n\tgithub.com/podhmo/gom v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace github.com/podhmo/gom => " + root + "\n",
		"app/main.gom": `package main

import dep "example.com/dep"

fn leftmost (e: dep.Expr) -> dep.Expr = match e {
  dep.Binary { x = left } -> left
  dep.Unary { x = inner } -> inner
}

fn main () -> Unit = ()
`,
	})
	mainLoc := filepath.Join(dir, "app", "main.gom")
	depGom := filepath.Join(dir, "dep", "dep.gom")

	hoverField := func(lineText string, line int) map[string]any {
		t.Helper()
		col := strings.Index(lineText, "x") + 1
		loc := fmt.Sprintf("%s:%d:%d", mainLoc, line, col)
		code, out, errout := invoke("inspect", "hover", "--loc", loc, "--json")
		if code != 0 || errout != "" {
			t.Fatalf("hover %s = code %d stderr %q, want success; out=%s", loc, code, errout, out)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("hover %s JSON: %v\n%s", loc, err, out)
		}
		sym, ok := got["symbol"].(map[string]any)
		if !ok || sym["kind"] != "field" || sym["name"] != "x" {
			t.Fatalf("symbol = %#v, want field x (full response %#v)", got["symbol"], got)
		}
		def, ok := sym["definition"].(map[string]any)
		if !ok || def["file"] != depGom {
			t.Fatalf("definition = %#v, want implementation dep.gom (full response %#v)", sym, got)
		}
		return def
	}

	binaryDef := hoverField(`  dep.Binary { x = left } -> left`, 6)
	if start := binaryDef["start"].(map[string]any); start["line"] != float64(4) {
		t.Fatalf("Binary x definition start = %#v, want line 4", start)
	}
	unaryDef := hoverField(`  dep.Unary { x = inner } -> inner`, 7)
	if start := unaryDef["start"].(map[string]any); start["line"] != float64(5) {
		t.Fatalf("Unary x definition start = %#v, want line 5 (not Binary's same-named payload)", start)
	}
}

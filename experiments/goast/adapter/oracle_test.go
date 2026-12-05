package adapter

import (
	"fmt"
	stdast "go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	gomast "github.com/podhmo/gom/experiments/goast/ast"
)

func concreteNodeName(v reflect.Value) string {
	for v.IsValid() {
		if v.Kind() == reflect.Interface {
			if v.IsNil() {
				return "<nil>"
			}
			v = v.Elem()
			continue
		}
		if v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return "<nil>"
			}
			return v.Type().Elem().Name()
		}
		if v.Kind() == reflect.Struct && v.NumField() == 1 && v.Type().Field(0).Name == "V0" {
			v = v.Field(0)
			continue
		}
		return v.Type().Name()
	}
	return "<invalid>"
}

func stdPreorderLabels(root stdast.Node) []string {
	labels := []string{}
	stdast.Inspect(root, func(node stdast.Node) bool {
		if node != nil {
			labels = append(labels, concreteNodeName(reflect.ValueOf(node)))
		}
		return true
	})
	return labels
}

func gomPreorderKeys(root gomast.Node) []string {
	keys := []string{}
	for _, node := range gomast.PreorderList(root) {
		keys = append(keys, fmt.Sprintf("%s@%d", concreteNodeName(reflect.ValueOf(node)), gomast.NodePos(node)))
	}
	return keys
}

func stdPreorderKeys(root stdast.Node) []string {
	keys := []string{}
	stdast.Inspect(root, func(node stdast.Node) bool {
		if node != nil {
			keys = append(keys, fmt.Sprintf("%s@%d", concreteNodeName(reflect.ValueOf(node)), node.Pos()))
		}
		return true
	})
	return keys
}

func gomPreorderEndKeys(root gomast.Node) []string {
	keys := []string{}
	for _, node := range gomast.PreorderList(root) {
		keys = append(keys, fmt.Sprintf("%s@%d", concreteNodeName(reflect.ValueOf(node)), gomast.NodeEnd(node)))
	}
	return keys
}

func stdPreorderEndKeys(root stdast.Node) []string {
	keys := []string{}
	stdast.Inspect(root, func(node stdast.Node) bool {
		if node != nil {
			keys = append(keys, fmt.Sprintf("%s@%d", concreteNodeName(reflect.ValueOf(node)), node.End()))
		}
		return true
	})
	return keys
}

func assertPreorderKeysEqual(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("preorder length: got %d want %d\ngot:  %v\nwant: %v", len(got), len(want), got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("preorder[%d]: got %s want %s\ngot:  %v\nwant: %v", i, got[i], want[i], got, want)
		}
	}
}

func firstSyntaxDifference(got, want reflect.Value, path string) string {
	if !got.IsValid() || !want.IsValid() {
		if got.IsValid() == want.IsValid() {
			return ""
		}
		return path + ": one value is invalid"
	}
	if got.Type() != want.Type() {
		return fmt.Sprintf("%s: type got %s want %s", path, got.Type(), want.Type())
	}
	switch got.Kind() {
	case reflect.Interface:
		if got.IsNil() || want.IsNil() {
			if got.IsNil() == want.IsNil() {
				return ""
			}
			return path + ": one interface is nil"
		}
		return firstSyntaxDifference(got.Elem(), want.Elem(), path)
	case reflect.Pointer:
		if got.IsNil() || want.IsNil() {
			if got.IsNil() == want.IsNil() {
				return ""
			}
			return path + ": one pointer is nil"
		}
		return firstSyntaxDifference(got.Elem(), want.Elem(), path)
	case reflect.Struct:
		for i := 0; i < got.NumField(); i++ {
			field := got.Type().Field(i)
			if field.Name == "Obj" || field.Name == "Scope" || field.Name == "Unresolved" {
				continue
			}
			if diff := firstSyntaxDifference(got.Field(i), want.Field(i), path+"."+field.Name); diff != "" {
				return diff
			}
		}
		return ""
	case reflect.Slice:
		if got.IsNil() != want.IsNil() {
			return path + ": one slice is nil"
		}
		if got.Len() != want.Len() {
			return fmt.Sprintf("%s: slice length got %d want %d", path, got.Len(), want.Len())
		}
		for i := 0; i < got.Len(); i++ {
			if diff := firstSyntaxDifference(got.Index(i), want.Index(i), fmt.Sprintf("%s[%d]", path, i)); diff != "" {
				return diff
			}
		}
		return ""
	case reflect.Map:
		if got.IsNil() != want.IsNil() {
			return path + ": one map is nil"
		}
		if got.Len() != want.Len() {
			return fmt.Sprintf("%s: map length got %d want %d", path, got.Len(), want.Len())
		}
		for _, key := range want.MapKeys() {
			gotValue := got.MapIndex(key)
			if !gotValue.IsValid() {
				return fmt.Sprintf("%s: missing map key %v", path, key)
			}
			if diff := firstSyntaxDifference(gotValue, want.MapIndex(key), fmt.Sprintf("%s[%v]", path, key)); diff != "" {
				return diff
			}
		}
		return ""
	default:
		if !reflect.DeepEqual(got.Interface(), want.Interface()) {
			return fmt.Sprintf("%s: got %#v want %#v", path, got.Interface(), want.Interface())
		}
		return ""
	}
}

func assertRoundTripPreservesSyntax(t *testing.T, got, want stdast.Node) {
	t.Helper()
	if diff := firstSyntaxDifference(reflect.ValueOf(got), reflect.ValueOf(want), concreteNodeName(reflect.ValueOf(want))); diff != "" {
		t.Fatalf("round-tripped syntax tree differs at %s", diff)
	}
}

func uniqueSorted(xs []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}

const oracleFixture = `// Package fixture exercises syntax-tree ordering.
package fixture

import (
	alias "fmt" // alias comment
	. "os"
)

const answer int = 40 + 2
const left, right int = 1, 2

type Pair[A any, B any] struct {
	A A ` + "`json:\"a\"`" + `
	B B
}

type Point struct {
	X, Y int
}

type Reader interface {
	Read(p []byte) (n int, err error)
}

type StringMap map[string]int
type NumChan chan<- int
type Array [3]int

func (p Pair[A, B]) First() A { return p.A }

func identity[T any](x T) T { return x }

func exercise(ch chan int, xs []int, m map[string]int, v any) {
label:
	;
	x := xs[0]
	y := []int{1, 2, 3}
	_ = y[0:1:2]
	z := &x
	*z++
	x += -1
	a, b := x, len(y)
	_, _ = a, b
	alias.Println("x", x)
	go func(v int) { ch <- v }(x)
	defer alias.Println("done")
	if q := x % 2; q == 0 {
		x++
	} else {
		x--
	}
outer:
	for i := 0; i < 3; i++ {
		if i == 2 {
			break outer
		}
		continue
	}
	for k, v := range m {
		_, _ = k, v
	}
	switch n := x; n {
	case 1, 2:
		fallthrough
	default:
	}
	switch input := v; typ := input.(type) {
	case int:
		_ = typ
	default:
	}
	select {
	case ch <- x:
	case got := <-ch:
		_ = got
	default:
	}
	var local int
	local = 1
	f := func(a int, rest ...int) int { return a + rest[0] + local }
	_ = f(1, 2)
	_ = v.(int)
	_ = (x)
	p := Pair[int, string]{A: 1, B: "one"}
	_ = p.A
	arr := [...]int{0: 1, 1: 2}
	_ = arr[0]
	_ = []int{1, 2}[0:2]
	return
}
`

func TestFromGoNodePreorderMatchesParsedGoOracle(t *testing.T) {
	fset := token.NewFileSet()
	stdFile, err := parser.ParseFile(fset, "fixture.go", oracleFixture, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	root, err := FromGoNode(stdFile)
	if err != nil {
		t.Fatal(err)
	}
	want := stdPreorderKeys(stdFile)
	assertPreorderKeysEqual(t, gomPreorderKeys(root), want)
	assertPreorderKeysEqual(t, gomPreorderEndKeys(root), stdPreorderEndKeys(stdFile))

	roundTripped, err := ToGoNode(root)
	if err != nil {
		t.Fatal(err)
	}
	assertPreorderKeysEqual(t, stdPreorderKeys(roundTripped), want)
}

func TestOracleFixtureCoversOrderedNodeShapes(t *testing.T) {
	fset := token.NewFileSet()
	stdFile, err := parser.ParseFile(fset, "fixture.go", oracleFixture, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, label := range stdPreorderLabels(stdFile) {
		seen[label] = true
	}
	required := []string{
		"ArrayType", "AssignStmt", "BasicLit", "BinaryExpr", "BlockStmt", "BranchStmt",
		"CallExpr", "CaseClause", "ChanType", "CommClause", "Comment", "CommentGroup",
		"CompositeLit", "DeclStmt", "DeferStmt", "Ellipsis", "EmptyStmt", "ExprStmt", "Field", "FieldList",
		"File", "ForStmt", "FuncDecl", "FuncLit", "FuncType", "GenDecl", "GoStmt",
		"Ident", "IfStmt", "ImportSpec", "IncDecStmt", "IndexExpr", "IndexListExpr",
		"InterfaceType", "KeyValueExpr", "LabeledStmt", "MapType", "ParenExpr", "RangeStmt",
		"ReturnStmt", "SelectStmt", "SelectorExpr", "SendStmt", "SliceExpr", "StarExpr",
		"StructType", "SwitchStmt", "TypeAssertExpr", "TypeSpec", "TypeSwitchStmt", "UnaryExpr",
		"ValueSpec",
	}
	missing := []string{}
	for _, label := range required {
		if !seen[label] {
			missing = append(missing, label)
		}
	}
	if len(missing) != 0 {
		t.Fatalf("fixture does not produce required node types: %v\nseen: %v", missing, uniqueSorted(stdPreorderLabels(stdFile)))
	}
}

func realGoCorpusFiles(t *testing.T) []string {
	t.Helper()
	goroot := build.Default.GOROOT
	if goroot == "" {
		t.Skip("GOROOT is unavailable")
	}
	packages := []string{"go/ast", "go/parser", "go/scanner", "go/token"}
	files := []string{}
	for _, pkg := range packages {
		dir := filepath.Join(goroot, "src", filepath.FromSlash(pkg))
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if entry.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if info.Size() > 100000 {
				return nil
			}
			files = append(files, path)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(files) == 0 {
		t.Skip("no small Go source files found in GOROOT corpus packages")
	}
	return files
}

func TestRealGoCorpusPreorderAndRoundTripMatchOracle(t *testing.T) {
	for _, filename := range realGoCorpusFiles(t) {
		filename := filename
		t.Run(filepath.ToSlash(strings.TrimPrefix(filename, build.Default.GOROOT+string(filepath.Separator))), func(t *testing.T) {
			fset := token.NewFileSet()
			stdFile, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			root, err := FromGoNode(stdFile)
			if err != nil {
				t.Fatal(err)
			}
			want := stdPreorderKeys(stdFile)
			assertPreorderKeysEqual(t, gomPreorderKeys(root), want)
			assertPreorderKeysEqual(t, gomPreorderEndKeys(root), stdPreorderEndKeys(stdFile))

			roundTripped, err := ToGoNode(root)
			if err != nil {
				t.Fatal(err)
			}
			assertPreorderKeysEqual(t, stdPreorderKeys(roundTripped), want)
		})
	}
}

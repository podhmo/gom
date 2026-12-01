package adapter

import (
	"fmt"
	stdast "go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"sort"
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

func gomPreorderLabels(root gomast.Node) []string {
	labels := []string{}
	for _, node := range gomast.PreorderList(root) {
		labels = append(labels, concreteNodeName(reflect.ValueOf(node)))
	}
	return labels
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

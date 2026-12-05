package adapter

import (
	"bytes"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	gomast "github.com/podhmo/gom/experiments/goast/ast"
	stdast "go/ast"
	"go/parser"
	"go/token"
)

func commentMapKeys(m stdast.CommentMap) []string {
	keys := []string{}
	for node, groups := range m {
		keys = append(keys, fmt.Sprintf("%s@%d:%d", concreteNodeName(reflect.ValueOf(node)), node.Pos(), len(groups)))
	}
	sort.Strings(keys)
	return keys
}

func TestFprintPrintsConvertedCoreNode(t *testing.T) {
	fset := token.NewFileSet()
	stdFile, err := parser.ParseFile(fset, "fixture.go", oracleFixture, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	root, err := FromGoNode(stdFile)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Fprint(&out, fset, root, stdast.NotNilFilter); err != nil {
		t.Fatal(err)
	}
	printed := out.String()
	if !strings.Contains(printed, "*ast.File") || !strings.Contains(printed, "BinaryExpr") {
		t.Fatalf("Fprint output does not contain converted AST nodes:\n%s", printed)
	}
}

func TestNewCommentMapMatchesGoOracle(t *testing.T) {
	fset := token.NewFileSet()
	stdFile, err := parser.ParseFile(fset, "fixture.go", oracleFixture, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	root, err := FromGoNode(stdFile)
	if err != nil {
		t.Fatal(err)
	}
	file := root.(gomast.Node_NodeFile).V0
	got, err := NewCommentMap(fset, root, file.Comments)
	if err != nil {
		t.Fatal(err)
	}
	want := stdast.NewCommentMap(fset, stdFile, stdFile.Comments)
	if gotKeys, wantKeys := commentMapKeys(got), commentMapKeys(want); !reflect.DeepEqual(gotKeys, wantKeys) {
		t.Fatalf("comment map keys:\ngot:  %v\nwant: %v", gotKeys, wantKeys)
	}
}

func TestSortImportsMatchesGoOracle(t *testing.T) {
	const source = `package fixture

import (
	"z"
	"a"
	"b"
	"a"
)

var _ = z.Value
var _ = a.Value
var _ = b.Value
`
	fset := token.NewFileSet()
	stdFile, err := parser.ParseFile(fset, "imports.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	root, err := FromGoNode(stdFile)
	if err != nil {
		t.Fatal(err)
	}
	file := root.(gomast.Node_NodeFile).V0

	oracleFset := token.NewFileSet()
	oracleFile, err := parser.ParseFile(oracleFset, "imports.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	stdast.SortImports(oracleFset, oracleFile)

	if err := SortImports(fset, file); err != nil {
		t.Fatal(err)
	}
	assertPreorderKeysEqual(t, gomPreorderKeys(gomast.Node_NodeFile{V0: file}), stdPreorderKeys(oracleFile))
}

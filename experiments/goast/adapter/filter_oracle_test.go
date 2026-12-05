package adapter

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	gomast "github.com/podhmo/gom/experiments/goast/ast"
	stdast "go/ast"
	"go/parser"
	"go/token"
)

const filterOracleSource = `package fixture

import "fmt"

const KeepConst = 1
const DropConst = 2

type KeepStruct struct {
	KeepField int
	DropField int
	*KeepEmbedded
	*DropEmbedded
}

type KeepInterface interface {
	KeepMethod()
	DropMethod()
}

type DropStruct struct {
	KeepField int
}

var KeepVar = struct {
	KeepField int
	DropField int
}{KeepField: 1, DropField: 2}
var DropVar = 1

func KeepFunc() { fmt.Println(KeepConst) }
func DropFunc() {}
`

func normalizedGoSyntax(t *testing.T, node stdast.Node) stdast.Node {
	t.Helper()
	core, err := FromGoNode(node)
	if err != nil {
		t.Fatal(err)
	}
	normalized, err := ToGoNode(core)
	if err != nil {
		t.Fatal(err)
	}
	return normalized
}

func syntaxDump(t *testing.T, node stdast.Node) string {
	t.Helper()
	var out bytes.Buffer
	if err := stdast.Fprint(&out, nil, node, stdast.NotNilFilter); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func parseFilterOracleFile(t *testing.T) (*token.FileSet, *stdast.File) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "filter.go", filterOracleSource, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return fset, file
}

func coreFileFromStd(t *testing.T, file *stdast.File) *gomast.File {
	t.Helper()
	root, err := FromGoNode(file)
	if err != nil {
		t.Fatal(err)
	}
	wrapper, ok := root.(gomast.Node_NodeFile)
	if !ok {
		t.Fatalf("converted %T is not a core file", root)
	}
	return wrapper.V0
}

func assertFilteredFileEqual(t *testing.T, got *gomast.File, want *stdast.File) {
	t.Helper()
	gotNode, err := ToGoNode(gomast.Node_NodeFile{V0: got})
	if err != nil {
		t.Fatal(err)
	}
	wantNode := normalizedGoSyntax(t, want)
	if !reflect.DeepEqual(gotNode, wantNode) {
		t.Fatalf("filtered syntax trees differ\ngot:\n%s\nwant:\n%s", syntaxDump(t, gotNode), syntaxDump(t, wantNode))
	}
}

func TestFilterFileGeneralMatchesGoOracle(t *testing.T) {
	keep := func(name string) bool { return strings.HasPrefix(name, "Keep") }

	_, input := parseFilterOracleFile(t)
	coreFile := coreFileFromStd(t, input)
	beforeNode, err := ToGoNode(gomast.Node_NodeFile{V0: coreFile})
	if err != nil {
		t.Fatal(err)
	}
	before := syntaxDump(t, beforeNode)
	got := gomast.FilterFileGeneral(coreFile, keep)
	afterNode, err := ToGoNode(gomast.Node_NodeFile{V0: coreFile})
	if err != nil {
		t.Fatal(err)
	}
	if after := syntaxDump(t, afterNode); after != before {
		t.Fatalf("pure filtering mutated its input\nbefore:\n%s\nafter:\n%s", before, after)
	}

	_, oracle := parseFilterOracleFile(t)
	wantHasDecls := stdast.FilterFile(oracle, stdast.Filter(keep))
	if got.V1 != wantHasDecls {
		t.Fatalf("has decls: got %v want %v", got.V1, wantHasDecls)
	}
	assertFilteredFileEqual(t, got.V0, oracle)
}

func TestFilterFileExportedMatchesGoOracle(t *testing.T) {
	_, input := parseFilterOracleFile(t)
	coreFile := coreFileFromStd(t, input)
	got := gomast.FilterFileExported(coreFile)

	_, oracle := parseFilterOracleFile(t)
	wantHasDecls := stdast.FileExports(oracle)
	if got.V1 != wantHasDecls {
		t.Fatalf("has decls: got %v want %v", got.V1, wantHasDecls)
	}
	assertFilteredFileEqual(t, got.V0, oracle)
}

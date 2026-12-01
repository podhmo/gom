package parser

import (
	"fmt"
	stdast "go/ast"
	stdparser "go/parser"
	"go/token"
	"reflect"
	"testing"

	"github.com/podhmo/gom/experiments/goast/adapter"
	gomast "github.com/podhmo/gom/experiments/goast/ast"
)

func parseGomFile(src string) (*stdast.File, error) {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	result := ParseFile(file, src)
	if len(result.Errors) != 0 {
		return nil, fmt.Errorf("gom parser errors: %#v", result.Errors)
	}
	node, err := adapter.ToGoNode(gomast.Node_NodeFile{V0: result.File})
	if err != nil {
		return nil, err
	}
	return node.(*stdast.File), nil
}

func parseStdFile(src string) (*stdast.File, error) {
	fset := token.NewFileSet()
	return stdparser.ParseFile(fset, "input.go", src, stdparser.SkipObjectResolution)
}

func TestParserOraclePackageAndImports(t *testing.T) {
	cases := []string{
		"package p\n",
		"package main\nimport \"fmt\"\n",
		"package p\nimport alias \"fmt\"\n",
		"package p\nimport . \"fmt\"\n",
		"package p\nimport (\n\t\"fmt\"\n\talias \"os\"\n\t. \"io\"\n)\n",
		"package p\nimport \"fmt\"\nimport \"os\"\n",
		"package p\nconst x = 1\n",
		"package p\nconst x int = 1 + 2*3\n",
		"package p\nconst (\n\tx = 1\n\ty = x + 2\n)\n",
		"package p\nvar x int\n",
		"package p\nvar x = -1\n",
		"package p\nvar x, y = 1, 2\n",
		"package p\nvar (\n\tx int = 1\n\ty = (x + 2) * 3\n)\n",
		"package p\nimport \"fmt\"\nconst x = fmt.Stringer\nvar y = !true\n",
		"package p\ntype T int\n",
		"package p\ntype T = int\n",
		"package p\ntype (\n\tT int\n\tU = string\n)\n",
		"package p\nvar x = f()\n",
		"package p\nvar x = f(1, y+2)\n",
		"package p\nvar x = f(1,)\n",
		"package p\nvar x = f(xs...)\n",
		"package p\nvar x = a[i]\n",
		"package p\nvar x = pair[int, string]\n",
		"package p\nvar x = a[1:2]\n",
		"package p\nvar x = a[:2]\n",
		"package p\nvar x = a[1:]\n",
		"package p\nvar x = a[1:2:3]\n",
		"package p\nvar x = v.(string)\n",
		"package p\nvar x = *p\n",
		"package p\nvar x = f()(1)[2].y\n",
		"package p\ntype A []int\n",
		"package p\ntype B [3]string\n",
		"package p\ntype C [...]int\n",
		"package p\ntype D *int\n",
		"package p\ntype E map[string]int\n",
		"package p\ntype F chan int\n",
		"package p\ntype G chan<- int\n",
		"package p\ntype H <-chan int\n",
		"package p\ntype I (int)\n",
		"package p\ntype J pkg.Type\n",
		"package p\ntype K pair[int, string]\n",
		"package p\ntype L []map[string]*pkg.Type[int]\n",
	}
	for i, src := range cases {
		t.Run(fmt.Sprintf("case%d", i), func(t *testing.T) {
			got, err := parseGomFile(src)
			if err != nil {
				t.Fatal(err)
			}
			want, err := parseStdFile(src)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("file mismatch:\ngot  %#v\nwant %#v", got, want)
			}
		})
	}
}

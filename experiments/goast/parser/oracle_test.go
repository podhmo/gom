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
	return stdparser.ParseFile(fset, "input.go", src, stdparser.SkipObjectResolution|stdparser.ParseComments)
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
		"package p\ntype F0 func()\n",
		"package p\ntype F1 func(int, string)\n",
		"package p\ntype F2 func(a int, b string)\n",
		"package p\ntype F3 func(a, b int)\n",
		"package p\ntype F4 func() int\n",
		"package p\ntype F5 func() (int, error)\n",
		"package p\ntype F6 func(...int)\n",
		"package p\ntype F7 func(x ...int)\n",
		"package p\ntype F8 func(a [3]int, b pair[int, string]) (err error)\n",
		"package p\ntype F9 func(a int, b int)\n",
		"package p\ntype F10 func() (a, b int)\n",
		"package p\ntype S0 struct{}\n",
		"package p\ntype S1 struct { x int; y string }\n",
		"package p\ntype S2 struct {\n\tx, y int `json:\"x\"`\n\tz *pkg.Type\n}\n",
		"package p\ntype S3 struct { pkg.Type; *T }\n",
		"package p\ntype S4 struct { x []int; y map[string]func(int) error }\n",
		"package p\ntype S5 struct { x [3]int; pair[int, string] }\n",
		"package p\ntype I0 interface{}\n",
		"package p\ntype I1 interface{ Read([]byte) (int, error) }\n",
		"package p\ntype I2 interface{ pkg.Reader; Close() error }\n",
		"package p\ntype I3 interface{ ~int | ~string }\n",
		"package p\ntype I4 interface{ pair[int, string] }\n",
		"package p\nvar x = []int{}\n",
		"package p\nvar x = []int{1, 2}\n",
		"package p\nvar x = []int{\n\t1,\n\t2,\n}\n",
		"package p\nvar x = [3]string{\"a\", \"b\"}\n",
		"package p\nvar x = struct{ A int }{A: 1}\n",
		"package p\nvar x = map[string]int{\"a\": 1, \"b\": 2}\n",
		"package p\nvar x = T{A: 1}\n",
		"package p\nvar x = pkg.T{A: 1}\n",
		"package p\nvar x = pair[int, string]{A: 1}\n",
		"package p\nvar x = [][]int{{1}, {2, 3}}\n",
		"package p\nvar x = []T{{A: 1}, {A: 2}}\n",
		"package p\nvar x = []int{0: 10, 2: 30}\n",
		"package p\nvar x = T{}.Field\n",
		"package p\nvar x = []int{1, 2}[0]\n",
		"package p\nvar x = f([]int{1, 2})\n",
		"package p\nvar x = &T{}\n",
		"package p\nfunc f()\n",
		"package p\nfunc f() {}\n",
		"package p\nfunc f(a int) int { return a }\n",
		"package p\nfunc f(a, b int) (int, error) { return a + b, nil }\n",
		"package p\nfunc f() {\n\tx := 1\n\treturn x\n}\n",
		"package p\nfunc f() { x := 1; y = x + 1; f(x) }\n",
		"package p\nfunc f() { const x = 1; var y int; type T int }\n",
		"package p\nfunc (r T) M(x int) int { return x }\n",
		"package p\nvar f = func(x int) int { return x }\n",
		"package p\nfunc f() { x++; x--; ch <- x; x += 1 }\n",
		"package p\nfunc f() { { x := 1 } }\n",
		"package p\nfunc f() { ; }\n",
		"package p\nfunc f() { if x { y() } }\n",
		"package p\nfunc f() { if x := g(); x { y() } }\n",
		"package p\nfunc f() { if x { y() } else { z() } }\n",
		"package p\nfunc f() { if x { y() } else if z { w() } }\n",
		"package p\nfunc f() { if (T{}).ok { y() } }\n",
		"package p\nfunc f() { if g(T{}) { y() } }\n",
		"package p\nfunc f() { if []bool{}[0] { y() } }\n",
		"package p\nfunc f() { for { x() } }\n",
		"package p\nfunc f() { for x { y() } }\n",
		"package p\nfunc f() { for i := 0; i < 3; i++ { y() } }\n",
		"package p\nfunc f() { for ; i < 3; i++ { y() } }\n",
		"package p\nfunc f() { for i := 0; ; i++ { y() } }\n",
		"package p\nfunc f() { for i := 0; i < 3; { y() } }\n",
		"package p\nfunc f() { for range xs { y() } }\n",
		"package p\nfunc f() { for x = range xs { y() } }\n",
		"package p\nfunc f() { for x := range xs { y() } }\n",
		"package p\nfunc f() { for i, v := range xs { y() } }\n",
		"package p\nfunc f() { L: for x { break L } }\n",
		"package p\nfunc f() { L: x(); goto L }\n",
		"package p\nfunc f() { go g(); defer h() }\n",
		"package p\nfunc f() { go func(x int) { h(x) }(1); defer func() { h() }() }\n",
		"package p\nfunc f() { switch x { case 1: y(); case 2, 3: z(); default: w() } }\n",
		"package p\nfunc f() { switch { case x: y(); default: z() } }\n",
		"package p\nfunc f() { switch v := g(); v { case 1: y() } }\n",
		"package p\nfunc f() { switch x := v.(type) { case int: y(); case string, bool: z(); default: w() } }\n",
		"package p\nfunc f() { switch x := v; x := v.(type) { case int: y() } }\n",
		"package p\nfunc f() { select { case x := <-ch: y(); case ch <- x: z(); default: w() } }\n",
		"package p\nfunc f() { select { case x, ok := <-ch: y(); case <-ch: z() } }\n",
		"package p\ntype List[T any] []T\n",
		"package p\ntype Pair[T any, U comparable] struct { left T; right U }\n",
		"package p\ntype Set[T ~int | ~string] map[T]bool\n",
		"package p\ntype Alias[T any] = []T\n",
		"package p\nfunc Identity[T any](x T) T { return x }\n",
		"package p\ntype Ptrs[T *int | *string] struct { v T }\n",
		"package p\ntype Parens[T (int)] struct { v T }\n",
		"package p\ntype StarOnly[T *int] struct { v T }\n",
		"package p\ntype StarArr[T *[]int] struct { v T }\n",
		"package p\ntype Lbrack[T []int] struct { v T }\n",
		"package p\ntype Arr [N]int\n",
		"package p\ntype ArrMul [N * M]int\n",
		"package p\ntype ArrCall [F(3)]int\n",
		"package p\nfunc f(ch chan int) {\n\t_ = (<-chan int)(ch)\n\t_ = (chan<- int)(ch)\n\t_ = <-ch\n}\n",
		"package p\nfunc f(ch chan chan int) {\n\t_ = (<-chan chan int)(ch)\n}\n",
		"package p\nfunc Combine[T, U any](x T, y U) {}\n",
		"package p\ntype B [N]int\n",
		"package p\ntype C [N+1]int\n",
		"// Package p documents the package.\npackage p\n",
		"package p\n// import doc\nimport \"fmt\" // fmt line\n",
		"package p\nimport (\n\t// fmt doc\n\t\"fmt\" // fmt line\n\t// os doc\n\talias \"os\"\n)\n",
		"package p\n// const doc\nconst (\n\t// x doc\n\tx = 1 // x line\n\ty = 2\n)\n",
		"package p\n// type doc\ntype (\n\t// T doc\n\tT int // T line\n)\n",
		"package p\n// f doc\nfunc f() {}\n",
		"package p\ntype S struct {\n\t// x doc\n\tx int `json:\"x\"` // x line\n\t// T doc\n\tT\n}\n",
		"package p\ntype I interface {\n\t// M doc\n\tM() // M line\n\t// R doc\n\tpkg.Reader\n\t~int // int line\n}\n",
		"// first\n// second\npackage p\n",
		"// detached\n\n// Package p documents the package.\npackage p\n",
		"/* multi\nline */\npackage p\n",
		"//go:build go1.18\n\npackage p\n",
		"//go:build go1.18 && linux\n\npackage p\n",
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

func parseGomExpr(src string) (stdast.Expr, error) {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	result := ParseExpr(file, src)
	if len(result.Errors) != 0 {
		return nil, fmt.Errorf("gom parser errors: %#v", result.Errors)
	}
	node, err := adapter.ToGoNode(gomast.Node_NodeExpr{V0: result.Expr})
	if err != nil {
		return nil, err
	}
	return node.(stdast.Expr), nil
}

func parseGomFileWithErrors(src string) (*stdast.File, int, error) {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	result := ParseFile(file, src)
	node, err := adapter.ToGoNode(gomast.Node_NodeFile{V0: result.File})
	if err != nil {
		return nil, 0, err
	}
	return node.(*stdast.File), len(result.Errors), nil
}

func TestParserErrorRecovery(t *testing.T) {
	cases := []struct {
		src         string
		wantBadDecl bool
		wantBadStmt bool
	}{
		{"package p\n) garbage\nvar y = 2\n", true, false},
		{"package p\nfunc f() {\n)\nx := 1\n}\n", false, true},
		{"package p\nvar x = )\nvar y = 2\n", false, false},
		{"package p\nfunc f() {\n}\n;;;\nconst z = 1\n", true, false},
	}
	for i, tc := range cases {
		t.Run(fmt.Sprintf("invalid%d", i), func(t *testing.T) {
			got, nerr, err := parseGomFileWithErrors(tc.src)
			if err != nil {
				t.Fatal(err)
			}
			if nerr == 0 {
				t.Fatalf("expected gom parse errors for %q", tc.src)
			}
			want, stdErr := parseStdFile(tc.src)
			if stdErr == nil {
				t.Fatalf("expected stdlib parse error for %q", tc.src)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("recovered file mismatch:\ngot  %#v\nwant %#v", got, want)
			}
			var badDecl, badStmt bool
			stdast.Inspect(got, func(n stdast.Node) bool {
				switch n.(type) {
				case *stdast.BadDecl:
					badDecl = true
				case *stdast.BadStmt:
					badStmt = true
				}
				return true
			})
			if badDecl != tc.wantBadDecl {
				t.Fatalf("BadDecl presence = %v, want %v for %q", badDecl, tc.wantBadDecl, tc.src)
			}
			if badStmt != tc.wantBadStmt {
				t.Fatalf("BadStmt presence = %v, want %v for %q", badStmt, tc.wantBadStmt, tc.src)
			}
		})
	}
}

func TestParserOracleParseExpr(t *testing.T) {
	cases := []string{
		"x",
		"1 + 2*3",
		"f(1, xs...)",
		"[]int{1, 2}",
		"func(x int) int { return x }",
		"<-ch",
		"pair[int, string]{A: 1}",
		"a[1:2:3]",
	}
	for i, src := range cases {
		t.Run(fmt.Sprintf("expr%d", i), func(t *testing.T) {
			got, err := parseGomExpr(src)
			if err != nil {
				t.Fatal(err)
			}
			want, err := stdparser.ParseExpr(src)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("expr mismatch:\ngot  %#v\nwant %#v", got, want)
			}
		})
	}
}

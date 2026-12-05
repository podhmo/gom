package parser

import (
	"fmt"
	stdast "go/ast"
	stdparser "go/parser"
	"go/scanner"
	"go/token"
	"reflect"
	"strings"
	"testing"

	"github.com/podhmo/gom/experiments/goast/adapter"
	gomast "github.com/podhmo/gom/experiments/goast/ast"
	"github.com/podhmo/gom/stdlib/option"
)

func parseGomFile(src string) (*stdast.File, error) {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	result := ParseFile(file, src, ParseComments)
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
	return parseStdFileMode(src, ParseComments)
}

func parseStdFileMode(src string, mode int64) (*stdast.File, error) {
	fset := token.NewFileSet()
	file, err := stdparser.ParseFile(fset, "input.go", src, stdparser.Mode(mode)|stdparser.SkipObjectResolution)
	if file != nil {
		// Object resolution compatibility is outside this experiment's AST surface.
		file.Scope = nil
	}
	return file, err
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
	result := ParseExpr(file, src, 0)
	if len(result.Errors) != 0 {
		return nil, fmt.Errorf("gom parser errors: %#v", result.Errors)
	}
	some, ok := result.Expr.(option.Option_Some[gomast.Expr])
	if !ok {
		return nil, fmt.Errorf("gom parser returned no expression: %#v", result.Errors)
	}
	node, err := adapter.ToGoNode(gomast.Node_NodeExpr{V0: some.V0})
	if err != nil {
		return nil, err
	}
	return node.(stdast.Expr), nil
}

func gomErrorStrings(errors []ParseError) []string {
	if len(errors) == 0 {
		return nil
	}
	out := make([]string, len(errors))
	for i, err := range errors {
		out[i] = fmt.Sprintf("%d:%d: %s", err.Pos.Line, err.Pos.Column, err.Message)
	}
	return out
}

func stdErrorStrings(err error) []string {
	list, ok := err.(scanner.ErrorList)
	if !ok {
		return []string{err.Error()}
	}
	out := make([]string, len(list))
	for i, item := range list {
		out[i] = fmt.Sprintf("%d:%d: %s", item.Pos.Line, item.Pos.Column, item.Msg)
	}
	return out
}

func parseGomFileWithErrors(src string) (*stdast.File, []ParseError, error) {
	return parseGomFileMode(src, ParseComments)
}

func parseGomFileMode(src string, mode int64) (*stdast.File, []ParseError, error) {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	result := ParseFile(file, src, mode)
	node, err := adapter.ToGoNode(gomast.Node_NodeFile{V0: result.File})
	if err != nil {
		return nil, nil, err
	}
	return node.(*stdast.File), result.Errors, nil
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
			got, gomErrs, err := parseGomFileWithErrors(tc.src)
			if err != nil {
				t.Fatal(err)
			}
			if len(gomErrs) == 0 {
				t.Fatalf("expected gom parse errors for %q", tc.src)
			}
			want, stdErr := parseStdFile(tc.src)
			if stdErr == nil {
				t.Fatalf("expected stdlib parse error for %q", tc.src)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("recovered file mismatch:\ngot  %#v\nwant %#v", got, want)
			}
			if gotErrs, wantErrs := gomErrorStrings(gomErrs), stdErrorStrings(stdErr); !reflect.DeepEqual(gotErrs, wantErrs) {
				t.Fatalf("error mismatch:\ngot  %q\nwant %q", gotErrs, wantErrs)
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

func TestParserTypeAndParameterRecovery(t *testing.T) {
	cases := []string{
		"package p\ntype T = )\nvar x = 1\n",
		"package p\ntype T = var x = 1\n",
		"package p\nvar x ) = 1\n",
		"package p\nfunc f(=, b int) {}\n",
		"package p\ntype S struct { (T) }\n",
		"package p\ntype S struct { *(T) }\n",
		"package p\ntype I interface { = }\n",
		"package p\nfunc f(a int, string) {}\n",
		"package p\nfunc f(a, b int, c) {}\n",
		"package p\nfunc f(a int, pkg.T) {}\n",
		"package p\nfunc f(a ...int, b string) {}\n",
		"package p\nfunc f() (...int) { return nil }\n",
		"package p\ntype T[P any, Q] int\n",
		"package p\ntype T[P, any] int\n",
		"package p\ntype T[P ...int] int\n",
		"package p\ntype T[P, Q] int\n",
		"package p\nconst x = 1 2\n",
		"package p\nfunc f(a 1) {}\n",
		"package p\nvar x = []int{1 2}\n",
		"package p\nvar x = (1\nvar y = 2\n",
	}
	for i, src := range cases {
		t.Run(fmt.Sprintf("type_recovery%d", i), func(t *testing.T) {
			got, gomErrs, err := parseGomFileWithErrors(src)
			if err != nil {
				t.Fatal(err)
			}
			if len(gomErrs) == 0 {
				t.Fatalf("expected gom parse errors for %q", src)
			}
			want, stdErr := parseStdFile(src)
			if stdErr == nil {
				t.Fatalf("expected stdlib parse error for %q", src)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("recovered file mismatch:\ngot  %#v\nwant %#v", got, want)
			}
			if gotErrs, wantErrs := gomErrorStrings(gomErrs), stdErrorStrings(stdErr); !reflect.DeepEqual(gotErrs, wantErrs) {
				t.Fatalf("error mismatch:\ngot  %q\nwant %q", gotErrs, wantErrs)
			}
		})
	}
}

func TestParserLessCommonErrorRecovery(t *testing.T) {
	cases := []string{
		"package p\nfunc f() { x, y++ }\n",
		"package p\nfunc f() { if x = true { } }\n",
		"package p\nfunc f() { if var x = true; x { } }\n",
		"package p\nfunc f() { if x\n{ } }\n",
		"package p\nfunc f() { if { } }\n",
		"package p\nfunc f() { if x; { } }\n",
		"package p\nfunc f() { for x = true { } }\n",
		"package p\nfunc f() { switch x = y { case 1: } }\n",
		"package p\nfunc f() { switch x = v.(type) { case int: } }\n",
		"package p\nfunc f() { for a, b, c := range xs { } }\n",
		"package p\nfunc f() { select { case a, b <- x: } }\n",
		"package p\nfunc f() { select { case a, b, c = <-ch: } }\n",
		"package p\nfunc f() { select { case a, b: } }\n",
		"package p\ntype X T[]\n",
		"package p\ntype X T[int string]\n",
		"package p\ntype X T[int\nstring]\n",
	}
	for i, src := range cases {
		t.Run(fmt.Sprintf("less_common%d", i), func(t *testing.T) {
			got, gomErrs, err := parseGomFileWithErrors(src)
			if err != nil {
				t.Fatal(err)
			}
			if len(gomErrs) == 0 {
				t.Fatalf("expected gom parse errors for %q", src)
			}
			want, stdErr := parseStdFile(src)
			if stdErr == nil {
				t.Fatalf("expected stdlib parse error for %q", src)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("recovered file mismatch:\ngot  %#v\nwant %#v", got, want)
			}
			if gotErrs, wantErrs := gomErrorStrings(gomErrs), stdErrorStrings(stdErr); !reflect.DeepEqual(gotErrs, wantErrs) {
				t.Fatalf("error mismatch:\ngot  %q\nwant %q", gotErrs, wantErrs)
			}
		})
	}
}

func stdErrorStringsOrNil(err error) []string {
	if err == nil {
		return nil
	}
	return stdErrorStrings(err)
}

func compareParserMode(t *testing.T, src string, mode int64) {
	t.Helper()
	got, gomErrs, err := parseGomFileMode(src, mode)
	if err != nil {
		t.Fatal(err)
	}
	want, stdErr := parseStdFileMode(src, mode)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mode %d file mismatch:\ngot  %#v\nwant %#v", mode, got, want)
	}
	if gotErrs, wantErrs := gomErrorStrings(gomErrs), stdErrorStringsOrNil(stdErr); !reflect.DeepEqual(gotErrs, wantErrs) {
		t.Fatalf("mode %d error mismatch:\ngot  %q\nwant %q", mode, gotErrs, wantErrs)
	}
}

func TestParserModeOracle(t *testing.T) {
	src := "//go:build go1.18\n\n// Package p documents p.\npackage p\n\n// import doc\nimport \"fmt\" // fmt line\n\n// const doc\nconst x = 1 // x line\n\n// f doc\nfunc f() { fmt.Println(x) }\n"
	cases := []struct {
		name string
		mode int64
	}{
		{"default", 0},
		{"parse comments", ParseComments},
		{"package clause only", PackageClauseOnly | ParseComments},
		{"imports only", ImportsOnly | ParseComments},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			compareParserMode(t, src, tc.mode)
		})
	}
}

func TestParserModeTruncationOracle(t *testing.T) {
	cases := []struct {
		name string
		src  string
		mode int64
	}{
		{"package clause ignores declarations", "package p\n)\n", PackageClauseOnly},
		{"imports only ignores declarations", "package p\nimport \"fmt\"\n)\n", ImportsOnly},
		{"full parse keeps bad declaration", "package p\n)\n", 0},
		{"import after declaration", "package p\nconst x = 1\nimport \"fmt\"\n", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			compareParserMode(t, tc.src, tc.mode)
		})
	}
}

func TestParserDeclarationErrorsMode(t *testing.T) {
	src := "package _\nconst x = 1\n"
	cases := []struct {
		name string
		mode int64
	}{
		{"default", 0},
		{"declaration errors", DeclarationErrors},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			compareParserMode(t, src, tc.mode)
		})
	}
}

func TestParserAllErrorsMode(t *testing.T) {
	var src strings.Builder
	src.WriteString("package p\n")
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&src, ")\nvar x%d = 1\n", i)
	}
	input := src.String()
	cases := []struct {
		name string
		mode int64
	}{
		{"default", 0},
		{"all errors", AllErrors},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			compareParserMode(t, input, tc.mode)
		})
	}
}

func TestParserErrorCapping(t *testing.T) {
	var src strings.Builder
	src.WriteString("package p\n")
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&src, ")\nvar x%d = 1\n", i)
	}
	input := src.String()
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(input))
	result := ParseFile(file, input, ParseComments)
	_, stdErr := parseStdFile(input)
	if gotErrs, wantErrs := gomErrorStrings(result.Errors), stdErrorStrings(stdErr); !reflect.DeepEqual(gotErrs, wantErrs) {
		t.Fatalf("capped error mismatch:\ngot  %q\nwant %q", gotErrs, wantErrs)
	}
	if len(result.Errors) != 11 {
		t.Fatalf("gom parser error count = %d, want 11", len(result.Errors))
	}
}

func TestParserNestingLimit(t *testing.T) {
	parenExpr := func(n int) string {
		return strings.Repeat("(", n) + "0" + strings.Repeat(")", n)
	}

	t.Run("valid below limit", func(t *testing.T) {
		fset := token.NewFileSet()
		src := parenExpr(99998)
		file := fset.AddFile("input.go", -1, len(src))
		result := ParseExpr(file, src, 0)
		if len(result.Errors) != 0 {
			t.Fatalf("gom parser errors below nesting limit: %#v", result.Errors)
		}
		if _, ok := result.Expr.(option.Option_Some[gomast.Expr]); !ok {
			t.Fatalf("gom parser returned no expression below nesting limit")
		}
		if _, err := stdparser.ParseExpr(src); err != nil {
			t.Fatalf("stdlib parser unexpectedly rejected below-limit input: %v", err)
		}
	})

	cases := []struct {
		name       string
		src        string
		wantColumn int
	}{
		{"parentheses", parenExpr(99999), 100001},
		{"binary chain", "0" + strings.Repeat("+0", 99999), 200000},
		{"selector chain", "x" + strings.Repeat(".y", 99999), 200000},
		{"composite literals", "[]int" + strings.Repeat("{", 99999) + strings.Repeat("}", 99999), 100004},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file := fset.AddFile("input.go", -1, len(tc.src))
			result := ParseExpr(file, tc.src, 0)
			if _, ok := result.Expr.(option.Option_None[gomast.Expr]); !ok {
				t.Fatalf("gom parser expression is not None after nesting bailout")
			}
			if len(result.Errors) != 1 {
				t.Fatalf("gom parser error count = %d, want 1: %#v", len(result.Errors), result.Errors)
			}
			gotErr := result.Errors[0]
			if gotErr.Message != "exceeded max nesting depth" {
				t.Fatalf("gom parser error message = %q", gotErr.Message)
			}
			if gotErr.Pos.Line != 1 || gotErr.Pos.Column != tc.wantColumn {
				t.Fatalf("gom parser error position = %d:%d, want 1:%d", gotErr.Pos.Line, gotErr.Pos.Column, tc.wantColumn)
			}
			_, stdErr := stdparser.ParseExpr(tc.src)
			wantStdErr := fmt.Sprintf("1:%d: exceeded max nesting depth", tc.wantColumn)
			if stdErr == nil || stdErr.Error() != wantStdErr {
				t.Fatalf("stdlib error = %v, want %q", stdErr, wantStdErr)
			}
		})
	}

	t.Run("file bailout result", func(t *testing.T) {
		src := "package p\nvar x = " + parenExpr(99999) + "\n"
		fset := token.NewFileSet()
		file := fset.AddFile("input.go", -1, len(src))
		result := ParseFile(file, src, ParseComments)
		if len(result.Errors) != 1 {
			t.Fatalf("gom parser error count = %d, want 1: %#v", len(result.Errors), result.Errors)
		}
		gotErr := result.Errors[0]
		if gotErr.Message != "exceeded max nesting depth" || gotErr.Pos.Line != 2 || gotErr.Pos.Column != 100009 {
			t.Fatalf("gom parser error = %d:%d %q, want 2:100009 exceeded max nesting depth", gotErr.Pos.Line, gotErr.Pos.Column, gotErr.Message)
		}
		got, err := adapter.ToGoNode(gomast.Node_NodeFile{V0: result.File})
		if err != nil {
			t.Fatal(err)
		}
		want, stdErr := parseStdFile(src)
		if stdErr == nil {
			t.Fatalf("stdlib parser unexpectedly accepted over-limit input")
		}
		// Object resolution compatibility is outside this experiment's AST surface.
		want.Scope = nil
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("bailout file mismatch:\ngot  %#v\nwant %#v", got, want)
		}
	})
}

func parseGomExprMode(src string, mode int64) (stdast.Expr, []ParseError, error) {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	result := ParseExpr(file, src, mode)
	if some, ok := result.Expr.(option.Option_Some[gomast.Expr]); ok {
		node, err := adapter.ToGoNode(gomast.Node_NodeExpr{V0: some.V0})
		if err != nil {
			return nil, nil, err
		}
		return node.(stdast.Expr), result.Errors, nil
	}
	return nil, result.Errors, nil
}

func compareParseExprMode(t *testing.T, src string, mode int64) {
	t.Helper()
	got, gomErrs, err := parseGomExprMode(src, mode)
	if err != nil {
		t.Fatal(err)
	}
	want, stdErr := stdparser.ParseExprFrom(token.NewFileSet(), "input.go", src, stdparser.Mode(mode))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expr mode %d AST mismatch:\ngot  %#v\nwant %#v", mode, got, want)
	}
	if gotErrs, wantErrs := gomErrorStrings(gomErrs), stdErrorStringsOrNil(stdErr); !reflect.DeepEqual(gotErrs, wantErrs) {
		t.Fatalf("expr mode %d error mismatch:\ngot  %q\nwant %q", mode, gotErrs, wantErrs)
	}
}

func TestParserParseExprModeOracle(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"missing commas", "f(1 2 3 4 5)"},
		{"scanner and parser errors", "x?=y"},
	}
	for _, tc := range cases {
		for _, mode := range []int64{0, AllErrors} {
			t.Run(fmt.Sprintf("%s/mode%d", tc.name, mode), func(t *testing.T) {
				compareParseExprMode(t, tc.src, mode)
			})
		}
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

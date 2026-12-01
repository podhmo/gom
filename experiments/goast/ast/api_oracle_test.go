//go:build goastcompat

package ast

import (
	"bytes"
	stdast "go/ast"
	"go/parser"
	"reflect"
	"strings"
	"testing"

	"go/token"
)

var (
	_ Expr = (*Ident)(nil)
	_ Expr = (*BinaryExpr)(nil)
	_ Stmt = (*ExprStmt)(nil)
	_ Stmt = (*AssignStmt)(nil)
	_ Decl = (*FuncDecl)(nil)
	_ Spec = (*TypeSpec)(nil)
)

type recordingVisitor struct{ names []string }

func (v *recordingVisitor) Visit(n Node) Visitor {
	if n == nil {
		return v
	}
	v.names = append(v.names, reflect.TypeOf(n).String())
	return v
}

func TestWalkPreorderAndInterfaces(t *testing.T) {
	x := &Ident{NamePos: 1, Name: "x"}
	y := &Ident{NamePos: 5, Name: "y"}
	bin := &BinaryExpr{X: x, OpPos: 3, Op: token.ADD, Y: y}

	v := &recordingVisitor{}
	Walk(v, bin)
	want := []string{"*ast.BinaryExpr", "*ast.Ident", "*ast.Ident"}
	if !reflect.DeepEqual(v.names, want) {
		t.Fatalf("Walk order = %#v, want %#v", v.names, want)
	}

	var preorder []string
	for n := range Preorder(bin) {
		preorder = append(preorder, reflect.TypeOf(n).String())
	}
	if !reflect.DeepEqual(preorder, want) {
		t.Fatalf("Preorder order = %#v, want %#v", preorder, want)
	}
}

func TestPreorderStack(t *testing.T) {
	x := &Ident{NamePos: 1, Name: "x"}
	y := &Ident{NamePos: 5, Name: "y"}
	bin := &BinaryExpr{X: x, OpPos: 3, Op: token.ADD, Y: y}

	type event struct {
		name  string
		depth int
	}
	var events []event
	PreorderStack(bin, nil, func(n Node, stack []Node) bool {
		events = append(events, event{reflect.TypeOf(n).String(), len(stack)})
		return true
	})
	want := []event{{"*ast.BinaryExpr", 0}, {"*ast.Ident", 1}, {"*ast.Ident", 1}}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("PreorderStack events = %#v, want %#v", events, want)
	}
}

func TestUnparenExportedWrapper(t *testing.T) {
	x := &Ident{NamePos: 8, Name: "x"}
	p := &ParenExpr{Lparen: 7, X: x, Rparen: 9}
	if got := Unparen(p); got != Expr(x) {
		t.Fatalf("Unparen = %#v, want x", got)
	}
}

func TestFileExportsFiltersDeclsAndFields(t *testing.T) {
	exportedValue := &Ident{Name: "Exported"}
	hiddenValue := &Ident{Name: "hidden"}
	valueSpec := &ValueSpec{Names: []*Ident{exportedValue, hiddenValue}}
	valueDecl := &GenDecl{Tok: token.CONST, Specs: []any{valueSpec}}

	exportedField := &Field{Names: []*Ident{{Name: "Exported"}}, Type: &Ident{Name: "int"}}
	hiddenField := &Field{Names: []*Ident{{Name: "hidden"}}, Type: &Ident{Name: "int"}}
	structType := &StructType{Fields: &FieldList{List: []*Field{exportedField, hiddenField}}}
	typeSpec := &TypeSpec{Name: &Ident{Name: "T"}, Type: structType}
	typeDecl := &GenDecl{Tok: token.TYPE, Specs: []any{typeSpec}}

	exportedFunc := &FuncDecl{Name: &Ident{Name: "ExportedFunc"}}
	hiddenFunc := &FuncDecl{Name: &Ident{Name: "hiddenFunc"}}
	file := &File{Decls: []any{valueDecl, typeDecl, exportedFunc, hiddenFunc}}

	if !FileExports(file) {
		t.Fatal("FileExports returned false")
	}
	if len(file.Decls) != 3 {
		t.Fatalf("len(Decls) = %d, want 3", len(file.Decls))
	}
	if len(valueSpec.Names) != 1 || valueSpec.Names[0] != exportedValue {
		t.Fatalf("value names = %#v", valueSpec.Names)
	}
	if len(structType.Fields.List) != 1 || structType.Fields.List[0] != exportedField {
		t.Fatalf("struct fields = %#v", structType.Fields.List)
	}
	if !structType.Incomplete {
		t.Fatal("StructType.Incomplete = false, want true")
	}
	if len(exportedField.Names) != 1 || exportedField.Names[0].Name != "Exported" {
		t.Fatalf("exported field names = %#v", exportedField.Names)
	}
}

func TestParseDirectiveMatchesGoOracle(t *testing.T) {
	input := "//go:generate stringer -type Op -trimprefix Op"
	got, ok := ParseDirective(100, input)
	if !ok {
		t.Fatal("ParseDirective returned false")
	}
	if got.Tool != "go" || got.Name != "generate" || got.Args != "stringer -type Op -trimprefix Op" {
		t.Fatalf("directive = %#v", got)
	}
	if got.Slash != 100 || got.ArgsPos != 114 {
		t.Fatalf("positions = slash %d args %d", got.Slash, got.ArgsPos)
	}
	args, err := got.ParseArgs()
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 5 {
		t.Fatalf("len(args) = %d, want 5: %#v", len(args), args)
	}
	wantArgs := []string{"stringer", "-type", "Op", "-trimprefix", "Op"}
	for i, want := range wantArgs {
		if args[i].Arg != want {
			t.Fatalf("args[%d] = %q, want %q", i, args[i].Arg, want)
		}
	}

	if _, ok := ParseDirective(0, "//go:"); ok {
		t.Fatal("ParseDirective accepted missing name")
	}
	if _, ok := ParseDirective(0, "/*go:generate x*/"); ok {
		t.Fatal("ParseDirective accepted block comment")
	}
}

func TestDirectiveParseArgsQuoted(t *testing.T) {
	d, ok := ParseDirective(0, "//go:generate cmd \"a b\" `c d` tail")
	if !ok {
		t.Fatal("ParseDirective returned false")
	}
	args, err := d.ParseArgs()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cmd", "a b", "c d", "tail"}
	if len(args) != len(want) {
		t.Fatalf("args = %#v", args)
	}
	for i := range want {
		if args[i].Arg != want[i] {
			t.Fatalf("args[%d] = %q, want %q", i, args[i].Arg, want[i])
		}
	}
}

func TestMergePackageFiles(t *testing.T) {
	docA := &CommentGroup{List: []*Comment{{Text: "// Package p documentation."}}}
	commentA := &CommentGroup{List: []*Comment{{Text: "// a"}}}
	commentB := &CommentGroup{List: []*Comment{{Text: "// b"}}}
	importA := &ImportSpec{Path: &BasicLit{Value: "\"x\""}}
	importB := &ImportSpec{Path: &BasicLit{Value: "\"x\""}}
	funcA := &FuncDecl{Doc: &CommentGroup{List: []*Comment{{Text: "// F doc"}}}, Name: &Ident{Name: "F"}}
	funcB := &FuncDecl{Name: &Ident{Name: "F"}}
	fileA := &File{
		Doc: docA, Package: 2, Name: &Ident{Name: "p"},
		Decls: []any{funcA}, FileStart: 1, FileEnd: 30,
		Imports: []*ImportSpec{importA}, Comments: []*CommentGroup{commentA},
	}
	fileB := &File{
		Package: 20, Name: &Ident{Name: "p"},
		Decls: []any{funcB}, FileStart: 19, FileEnd: 50,
		Imports: []*ImportSpec{importB}, Comments: []*CommentGroup{commentB},
	}
	pkg := &Package{Name: "p", Files: map[string]*File{"b.go": fileB, "a.go": fileA}}

	merged := MergePackageFiles(pkg, FilterFuncDuplicates|FilterImportDuplicates)
	if merged.Package != 2 {
		t.Fatalf("Package pos = %d, want 2", merged.Package)
	}
	if merged.Doc == nil || len(merged.Doc.List) != 1 {
		t.Fatalf("merged doc = %#v", merged.Doc)
	}
	if len(merged.Decls) != 1 || merged.Decls[0] != any(funcA) {
		t.Fatalf("merged decls = %#v", merged.Decls)
	}
	if len(merged.Imports) != 1 || merged.Imports[0] != importA {
		t.Fatalf("merged imports = %#v", merged.Imports)
	}
	if len(merged.Comments) != 2 || merged.Comments[0] != commentA || merged.Comments[1] != commentB {
		t.Fatalf("merged comments = %#v", merged.Comments)
	}
	if merged.FileStart != 1 || merged.FileEnd != 50 {
		t.Fatalf("bounds = %d..%d", merged.FileStart, merged.FileEnd)
	}

	noComments := MergePackageFiles(pkg, FilterUnassociatedComments)
	if len(noComments.Comments) != 0 {
		t.Fatalf("filtered comments = %#v", noComments.Comments)
	}
}

func convertTestIdent(x *stdast.Ident) *Ident {
	if x == nil {
		return nil
	}
	return &Ident{NamePos: x.NamePos, Name: x.Name}
}

func convertTestBasicLit(x *stdast.BasicLit) *BasicLit {
	if x == nil {
		return nil
	}
	return &BasicLit{ValuePos: x.ValuePos, Kind: x.Kind, Value: x.Value, ValueEnd: x.ValueEnd}
}

func convertTestImportSpec(x *stdast.ImportSpec) *ImportSpec {
	if x == nil {
		return nil
	}
	return &ImportSpec{
		Name: convertTestIdent(x.Name), Path: convertTestBasicLit(x.Path),
		EndPos: x.EndPos,
	}
}

func convertTestCommentGroup(x *stdast.CommentGroup) *CommentGroup {
	if x == nil {
		return nil
	}
	list := make([]*Comment, len(x.List))
	for i, c := range x.List {
		list[i] = &Comment{Slash: c.Slash, Text: c.Text}
	}
	return &CommentGroup{List: list}
}

func convertTestImportFile(x *stdast.File) *File {
	out := &File{
		Doc: convertTestCommentGroup(x.Doc), Package: x.Package, Name: convertTestIdent(x.Name),
		FileStart: x.FileStart, FileEnd: x.FileEnd, GoVersion: x.GoVersion,
	}
	for _, d := range x.Decls {
		if gd, ok := d.(*stdast.GenDecl); ok {
			specs := make([]any, len(gd.Specs))
			for i, s := range gd.Specs {
				specs[i] = convertTestImportSpec(s.(*stdast.ImportSpec))
			}
			out.Decls = append(out.Decls, &GenDecl{Doc: convertTestCommentGroup(gd.Doc), TokPos: gd.TokPos, Tok: gd.Tok, Lparen: gd.Lparen, Specs: specs, Rparen: gd.Rparen})
		}
	}
	for _, imp := range x.Imports {
		out.Imports = append(out.Imports, convertTestImportSpec(imp))
	}
	for _, cg := range x.Comments {
		out.Comments = append(out.Comments, convertTestCommentGroup(cg))
	}
	return out
}

func TestSortImportsUsesFileSetLines(t *testing.T) {
	src := "package p\n\nimport (\n\t\"z\"\n\t\"a\"\n)\n"
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, "x.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	file := convertTestImportFile(parsed)
	SortImports(fset, file)
	if len(file.Imports) != 2 {
		t.Fatalf("imports = %#v", file.Imports)
	}
	if file.Imports[0].Path.Value != "\"a\"" || file.Imports[1].Path.Value != "\"z\"" {
		t.Fatalf("import order = %q, %q", file.Imports[0].Path.Value, file.Imports[1].Path.Value)
	}
}

func TestNewPackageResolvesAcrossFileScope(t *testing.T) {
	declIdent := &Ident{NamePos: 10, Name: "x"}
	obj := NewObj(Var, "x")
	obj.Decl = declIdent
	fileScope := NewScope(nil)
	fileScope.Insert(obj)
	use := &Ident{NamePos: 20, Name: "x"}
	file := &File{
		Package: 1, Name: &Ident{Name: "p"}, FileStart: 1, FileEnd: 30,
		Scope: fileScope, Unresolved: []*Ident{use},
	}
	pkg, err := NewPackage(token.NewFileSet(), map[string]*File{"x.go": file}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Name != "p" {
		t.Fatalf("pkg name = %q", pkg.Name)
	}
	if use.Obj != obj {
		t.Fatalf("use.Obj = %#v, want %#v", use.Obj, obj)
	}
	if len(file.Unresolved) != 0 {
		t.Fatalf("unresolved = %#v", file.Unresolved)
	}
}

func TestFprintPrintsGeneratedNodeShape(t *testing.T) {
	var buf bytes.Buffer
	err := Fprint(&buf, nil, &Ident{NamePos: 3, Name: "x"}, NotNilFilter)
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "ast.Ident") || !strings.Contains(out, "NamePos: 3") || !strings.Contains(out, "Name: \"x\"") {
		t.Fatalf("Fprint output = %q", out)
	}
	if strings.Contains(out, "GomNode") {
		t.Fatalf("Fprint output exposes adaptation marker: %q", out)
	}
}

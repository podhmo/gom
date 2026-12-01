package ast

import (
	"reflect"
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

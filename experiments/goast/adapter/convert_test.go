package adapter

import (
	gomast "github.com/podhmo/gom/experiments/goast/ast"
	"github.com/podhmo/gom/stdlib/option"
	stdast "go/ast"
	"go/token"
	"testing"
)

func TestToGoExprConvertsBinaryTree(t *testing.T) {
	x := &gomast.Ident{NamePos: token.Pos(10), Name: "abc"}
	y := &gomast.Ident{NamePos: token.Pos(16), Name: "d"}
	bin := &gomast.BinaryExpr{
		X:     gomast.Expr_ExprIdent{V0: x},
		OpPos: token.Pos(14),
		Op:    token.ADD,
		Y:     gomast.Expr_ExprIdent{V0: y},
	}
	converted, err := ToGoExpr(gomast.Expr_ExprBinary{V0: bin})
	if err != nil {
		t.Fatal(err)
	}
	got, ok := converted.(*stdast.BinaryExpr)
	if !ok {
		t.Fatalf("got %T", converted)
	}
	if got.Pos() != token.Pos(10) || got.End() != token.Pos(17) {
		t.Fatalf("positions: %v..%v", got.Pos(), got.End())
	}
	if got.X.(*stdast.Ident).Name != "abc" || got.Y.(*stdast.Ident).Name != "d" {
		t.Fatalf("children: %#v", got)
	}
}

func TestToGoExprConvertsOptionBoundaries(t *testing.T) {
	x := &gomast.Ident{NamePos: token.Pos(1), Name: "xs"}
	lo := &gomast.Ident{NamePos: token.Pos(4), Name: "i"}
	slice := &gomast.SliceExpr{
		X:      gomast.Expr_ExprIdent{V0: x},
		Lbrack: token.Pos(3),
		Low:    option.Option_Some[gomast.Expr]{V0: gomast.Expr_ExprIdent{V0: lo}},
		High:   option.Option_None[gomast.Expr]{},
		Max:    option.Option_None[gomast.Expr]{},
		Rbrack: token.Pos(6),
	}
	converted, err := ToGoExpr(gomast.Expr_ExprSlice{V0: slice})
	if err != nil {
		t.Fatal(err)
	}
	got := converted.(*stdast.SliceExpr)
	if got.Low.(*stdast.Ident).Name != "i" || got.High != nil || got.Max != nil {
		t.Fatalf("option conversion: %#v", got)
	}
}

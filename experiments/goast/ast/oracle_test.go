package ast

import (
	stdast "go/ast"
	"go/token"
	"testing"
)

func oracleBinary() (*BinaryExpr, *stdast.BinaryExpr) {
	x := &Ident{NamePos: token.Pos(10), Name: "abc"}
	y := &Ident{NamePos: token.Pos(16), Name: "d"}
	gomBin := &BinaryExpr{
		X:     GExpr_ExprIdent{V0: x},
		OpPos: token.Pos(14),
		Op:    token.ADD,
		Y:     GExpr_ExprIdent{V0: y},
	}
	stdx := &stdast.Ident{NamePos: token.Pos(10), Name: "abc"}
	stdy := &stdast.Ident{NamePos: token.Pos(16), Name: "d"}
	stdBin := &stdast.BinaryExpr{X: stdx, OpPos: token.Pos(14), Op: token.ADD, Y: stdy}
	return gomBin, stdBin
}

func TestExprPositionsMatchGoOracle(t *testing.T) {
	gomBin, stdBin := oracleBinary()
	if got, want := ExprPos(GExpr_ExprBinary{V0: gomBin}), stdBin.Pos(); got != want {
		t.Fatalf("Pos: got %v want %v", got, want)
	}
	if got, want := ExprEnd(GExpr_ExprBinary{V0: gomBin}), stdBin.End(); got != want {
		t.Fatalf("End: got %v want %v", got, want)
	}
}

func gomNodeLabel(n GNode) string {
	if node, ok := n.(GNode_NodeExpr); ok {
		switch e := node.V0.(type) {
		case GExpr_ExprBinary:
			return "binary"
		case GExpr_ExprIdent:
			return e.V0.Name
		}
	}
	return "?"
}

func TestPreorderMatchesGoOracle(t *testing.T) {
	gomBin, stdBin := oracleBinary()
	gomNodes := PreorderList(GNode_NodeExpr{V0: GExpr_ExprBinary{V0: gomBin}})
	got := make([]string, 0, len(gomNodes))
	for _, n := range gomNodes {
		got = append(got, gomNodeLabel(n))
	}
	want := []string{}
	stdast.Inspect(stdBin, func(n stdast.Node) bool {
		switch x := n.(type) {
		case *stdast.BinaryExpr:
			want = append(want, "binary")
		case *stdast.Ident:
			want = append(want, x.Name)
		}
		return true
	})
	if len(got) != len(want) {
		t.Fatalf("preorder length: got %v want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("preorder[%d]: got %v want %v (%v vs %v)", i, got[i], want[i], got, want)
		}
	}
}

func TestUnparenMatchesGoOracle(t *testing.T) {
	x := &Ident{NamePos: token.Pos(8), Name: "x"}
	p1 := &ParenExpr{Lparen: token.Pos(7), X: GExpr_ExprIdent{V0: x}, Rparen: token.Pos(9)}
	p2 := &ParenExpr{Lparen: token.Pos(6), X: GExpr_ExprParen{V0: p1}, Rparen: token.Pos(10)}
	got := Unparen(GExpr_ExprParen{V0: p2})
	gotIdent, ok := got.(GExpr_ExprIdent)
	if !ok || gotIdent.V0 != x {
		t.Fatalf("Unparen did not reach innermost identifier: %#v", got)
	}

	stdx := &stdast.Ident{NamePos: token.Pos(8), Name: "x"}
	stdp1 := &stdast.ParenExpr{Lparen: token.Pos(7), X: stdx, Rparen: token.Pos(9)}
	stdp2 := &stdast.ParenExpr{Lparen: token.Pos(6), X: stdp1, Rparen: token.Pos(10)}
	if stdast.Unparen(stdp2) != stdx {
		t.Fatal("go/ast oracle precondition failed")
	}
}

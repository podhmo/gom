package rt_test

import (
	"strings"
	"testing"

	"github.com/podhmo/gom/rt"
)

func TestShapeDisplayAndOperands(t *testing.T) {
	v := &rt.Shape{Kind: rt.ShapeList, Elems: []*rt.Shape{
		{Kind: rt.ShapeTuple, Elems: []*rt.Shape{
			{Kind: rt.ShapeInt, Int: 1},
			{Kind: rt.ShapeString, String: "x"},
		}},
		{Kind: rt.ShapeRecord, Fields: []rt.ShapeField{{Name: "on", Value: &rt.Shape{Kind: rt.ShapeBool, Bool: true}}}},
		{Kind: rt.ShapeVariant, Name: "Circle", Fields: []rt.ShapeField{{Name: "radius", Value: &rt.Shape{Kind: rt.ShapeFloat, Float: 1.5, FloatWidth: 64}}}},
	}}
	if got, want := rt.ShowShape(v), `[(1, "x"), ({ on = true }), (Circle ~radius: 1.5)]`; got != want {
		t.Fatalf("ShowShape = %q, want %q", got, want)
	}
	if got, want := rt.DisplayShape(&rt.Shape{Kind: rt.ShapeString, String: "x"}), `x`; got != want {
		t.Fatalf("root string = %q, want %q", got, want)
	}
	var sb strings.Builder
	rt.WriteShapeOperand(&sb, &rt.Shape{Kind: rt.ShapeString, String: "x"})
	if got, want := sb.String(), `"x"`; got != want {
		t.Fatalf("nested string = %q, want %q", got, want)
	}
}

func TestEqualShape(t *testing.T) {
	variant := func(identity string, n int64) *rt.Shape {
		return &rt.Shape{Kind: rt.ShapeVariant, Name: identity[strings.IndexByte(identity, 0)+1:], Identity: identity, Fields: []rt.ShapeField{{Value: &rt.Shape{Kind: rt.ShapeInt, Int: n}}}}
	}
	if !rt.EqualShape(variant("pkg\x00C", 1), variant("pkg\x00C", 1)) {
		t.Fatal("same constructor identity compares false")
	}
	if rt.EqualShape(variant("a\x00C", 1), variant("b\x00C", 1)) {
		t.Fatal("distinct constructor identities compare true")
	}
	if rt.EqualShape(
		&rt.Shape{Kind: rt.ShapeFloat, Float: float64(float32(0.1)), FloatWidth: 32},
		&rt.Shape{Kind: rt.ShapeFloat, Float: 0.1},
	) {
		t.Fatal("distinct float payloads compare true")
	}
	if !rt.EqualShape(
		&rt.Shape{Kind: rt.ShapeFloat, Float: 0.1, FloatWidth: 32},
		&rt.Shape{Kind: rt.ShapeFloat, Float: 0.1, FloatWidth: 64},
	) {
		t.Fatal("equal numeric payloads ignore display width metadata")
	}
	if rt.EqualShape(
		&rt.Shape{Kind: rt.ShapeFunc, FuncIdentity: []int{1}},
		&rt.Shape{Kind: rt.ShapeFunc, FuncIdentity: []int{1}},
	) {
		t.Fatal("non-comparable function identity compares true")
	}
	type interfaceToken struct{ V any }
	if rt.EqualShape(
		&rt.Shape{Kind: rt.ShapeFunc, FuncIdentity: interfaceToken{V: []int{1}}},
		&rt.Shape{Kind: rt.ShapeFunc, FuncIdentity: interfaceToken{V: []int{1}}},
	) {
		t.Fatal("function identity with non-comparable interface payload compares true")
	}
}

func TestWidthAndFloatHelpers(t *testing.T) {
	if got, want := rt.WrapInt(32, false, 0xffffffff), int64(-1); got != want {
		t.Fatalf("signed wrap = %d, want %d", got, want)
	}
	if got, want := rt.WrapInt(32, true, 0xffffffff), int64(0xffffffff); got != want {
		t.Fatalf("unsigned wrap = %d, want %d", got, want)
	}
	if got, want := rt.FormatInt(-1, true), "18446744073709551615"; got != want {
		t.Fatalf("unsigned format = %q, want %q", got, want)
	}
	rounded := rt.RoundFloat32(16777217)
	if got, want := rounded, float64(16777216); got != want {
		t.Fatalf("float32 rounding = %v, want %v", got, want)
	}
	if got, want := rt.FormatFloat(float64(float32(0.1)), 32), "0.1"; got != want {
		t.Fatalf("float32 format = %q, want %q", got, want)
	}
}

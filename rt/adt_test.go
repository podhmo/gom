package rt_test

import (
	"reflect"
	"testing"

	"github.com/podhmo/gom/rt"
)

type adtShape interface{ isADTShape() }
type adtShapeCircle struct{ Radius float64 }
type adtShapeEmpty struct{}

func (adtShapeCircle) isADTShape() {}
func (adtShapeEmpty) isADTShape()  {}

type adtBox[A any] interface{ isADTBox() A }
type adtBoxBoxed[A any] struct{ V0 A }
type adtBoxNada[A any] struct{}

func (b adtBoxBoxed[A]) isADTBox() A { return b.V0 }
func (adtBoxNada[A]) isADTBox() A    { var zero A; return zero }

func registerShapeADT(t *testing.T) {
	t.Helper()
	rt.RegisterADT(rt.TypeOf[adtShape](), 0,
		rt.ADTVariantSchema{
			Name: "Circle", Type: rt.TypeOf[adtShapeCircle](),
			Fields: []rt.ADTFieldSchema{{Name: "radius"}},
			Construct: func(args ...any) any {
				return adtShapeCircle{Radius: args[0].(float64)}
			},
		},
		rt.ADTVariantSchema{
			Name: "Empty", Type: rt.TypeOf[adtShapeEmpty](),
			Construct: func(args ...any) any {
				return adtShapeEmpty{}
			},
		})
}

func registerBoxSchema(t *testing.T) {
	t.Helper()
	rt.RegisterADT(rt.TypeOf[adtBox[any]](), 1,
		rt.ADTVariantSchema{Name: "Boxed", Type: rt.TypeOf[adtBoxBoxed[any]](), Fields: []rt.ADTFieldSchema{{}}},
		rt.ADTVariantSchema{Name: "Nada", Type: rt.TypeOf[adtBoxNada[any]]()})
}

func TestLookupADTMonomorphicConstructors(t *testing.T) {
	registerShapeADT(t)
	meta, ok := rt.LookupADT(rt.TypeOf[adtShape]())
	if !ok {
		t.Fatal("LookupADT shape not found")
	}
	if meta.Name != "adtShape" || meta.TypeParams != 0 || len(meta.Variants) != 2 {
		t.Fatalf("unexpected metadata: %#v", meta)
	}
	circle := meta.Variants[0]
	if circle.Name != "Circle" || circle.Construct == nil {
		t.Fatalf("Circle is not constructable: %#v", circle)
	}
	if len(circle.Fields) != 1 || circle.Fields[0].Name != "radius" || circle.Fields[0].Type != reflect.TypeOf(float64(0)) {
		t.Fatalf("unexpected Circle fields: %#v", circle.Fields)
	}
	if got := circle.Construct(1.5); got != (adtShapeCircle{Radius: 1.5}) {
		t.Fatalf("Construct = %#v", got)
	}
}

func TestLookupADTGenericSchemaAndConcreteOverlay(t *testing.T) {
	registerBoxSchema(t)
	concrete := rt.TypeOf[adtBox[int]]()

	schemaOnly, ok := rt.LookupADT(concrete)
	if !ok {
		t.Fatal("LookupADT concrete Box not found through schema")
	}
	if schemaOnly.SchemaOwner != rt.TypeOf[adtBox[any]]() {
		t.Fatalf("SchemaOwner = %v", schemaOnly.SchemaOwner)
	}
	if schemaOnly.Variants[0].Construct != nil {
		t.Fatal("schema-only generic lookup unexpectedly constructable")
	}

	rt.RegisterADTConstructors(concrete,
		rt.ADTConstructor{
			Name: "Boxed", Type: rt.TypeOf[adtBoxBoxed[int]](), Fields: []rt.ADTFieldSchema{{}},
			Construct: func(args ...any) any {
				return adtBoxBoxed[int]{V0: args[0].(int)}
			},
		},
		rt.ADTConstructor{
			Name: "Nada", Type: rt.TypeOf[adtBoxNada[int]](),
			Construct: func(args ...any) any {
				return adtBoxNada[int]{}
			},
		})

	meta, ok := rt.LookupADT(concrete)
	if !ok {
		t.Fatal("LookupADT concrete Box not found after constructor registration")
	}
	boxed := meta.Variants[0]
	if boxed.Construct == nil {
		t.Fatal("Boxed constructor missing")
	}
	if boxed.Type != rt.TypeOf[adtBoxBoxed[int]]() {
		t.Fatalf("Boxed exact type = %v", boxed.Type)
	}
	if boxed.Fields[0].Type != reflect.TypeOf(0) {
		t.Fatalf("Boxed payload type = %v", boxed.Fields[0].Type)
	}
	if got := boxed.Construct(42); got != (adtBoxBoxed[int]{V0: 42}) {
		t.Fatalf("Construct = %#v", got)
	}
}

func TestLookupADTCopiesMetadata(t *testing.T) {
	registerShapeADT(t)
	meta, ok := rt.LookupADT(rt.TypeOf[adtShape]())
	if !ok {
		t.Fatal("LookupADT shape not found")
	}
	meta.Variants[0].Fields[0].Name = "mutated"
	again, _ := rt.LookupADT(rt.TypeOf[adtShape]())
	if again.Variants[0].Fields[0].Name != "radius" {
		t.Fatalf("registry metadata mutated: %#v", again.Variants[0].Fields[0])
	}
}

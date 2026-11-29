package rt_test

import (
	"reflect"
	"testing"

	"github.com/podhmo/gom/rt"
	"github.com/podhmo/gom/stdlib/list"
)

func showInterpolated[T any](v T) string { return rt.ShowDisplay(v) }

func benchmarkIntList() list.List[int] {
	xs := make(list.List[int], 1024)
	for i := range xs {
		xs[i] = i
	}
	return xs
}

func eagerShapeForBench(v reflect.Value, depth int) *rt.Shape {
	if depth > 64 {
		return &rt.Shape{Kind: rt.ShapeInvalid, InvalidText: "<cycle>"}
	}
	if v.Kind() == reflect.Interface {
		return eagerShapeForBench(v.Elem(), depth)
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return &rt.Shape{Kind: rt.ShapeInt, Int: v.Int()}
	case reflect.Slice, reflect.Array:
		out := &rt.Shape{Kind: rt.ShapeList, Elems: make([]*rt.Shape, v.Len())}
		for i := 0; i < v.Len(); i++ {
			out.Elems[i] = eagerShapeForBench(v.Index(i), depth+1)
		}
		return out
	}
	return &rt.Shape{Kind: rt.ShapeInvalid, InvalidText: "unexpected"}
}

func BenchmarkShowRuntimeIntList(b *testing.B) {
	xs := benchmarkIntList()
	b.Run("lazy", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = showInterpolated(xs)
		}
	})
	b.Run("eager", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = rt.ShowShape(eagerShapeForBench(reflect.ValueOf(xs), 0))
		}
	})
}

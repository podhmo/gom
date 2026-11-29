package bench

import (
	"strconv"
	"testing"
)

var sinkI64 int64
var sinkF64 float64
var sinkList []int64

var (
	opaqueGomPlus            = Plus
	opaqueHandPlus           = handPlus
	gomInput       Shape     = Shape_Rect{W: 2, H: 3}
	handInput      handShape = handRect{w: 2, h: 3}
)

func BenchmarkDispatch(b *testing.B) {
	b.Run("gom", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomPlus(20)(22)
		}
	})
	b.Run("handwritten", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandPlus(20)(22)
		}
	})
}

func BenchmarkMatch(b *testing.B) {
	b.Run("gom", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkF64 = Area(gomInput)
		}
	})
	b.Run("handwritten", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkF64 = handArea(handInput)
		}
	})
}

func BenchmarkAllocation(b *testing.B) {
	for _, n := range []int64{8, 64} {
		b.Run("gom/"+itoa(n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				sinkList = Build(n)
			}
		})
		b.Run("handwritten/"+itoa(n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				sinkList = handBuild(n)
			}
		})
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

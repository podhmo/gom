package bench

import (
	"strconv"
	"testing"
)

var sinkI64 int64
var sinkF64 float64
var sinkList []int64
var sinkAny any

var (
	gomf2p0Input        F2P0      = F2P0_F2P0C1{}
	handf2p0Input       handF2P0  = handF2P0C1{}
	gomf2p1Input        F2P1      = F2P1_F2P1C1{X: 3}
	handf2p1Input       handF2P1  = handF2P1C1{X: 3}
	gomf2p2Input        F2P2      = F2P2_F2P2C1{X: 3, Y: 4}
	handf2p2Input       handF2P2  = handF2P2C1{X: 3, Y: 4}
	gomf4p0Input        F4P0      = F4P0_F4P0C3{}
	handf4p0Input       handF4P0  = handF4P0C3{}
	gomf4p1Input        F4P1      = F4P1_F4P1C3{X: 3}
	handf4p1Input       handF4P1  = handF4P1C3{X: 3}
	gomf4p2Input        F4P2      = F4P2_F4P2C3{X: 3, Y: 4}
	handf4p2Input       handF4P2  = handF4P2C3{X: 3, Y: 4}
	gomf8p0Input        F8P0      = F8P0_F8P0C7{}
	handf8p0Input       handF8P0  = handF8P0C7{}
	gomf8p1Input        F8P1      = F8P1_F8P1C7{X: 3}
	handf8p1Input       handF8P1  = handF8P1C7{X: 3}
	gomf8p2Input        F8P2      = F8P2_F8P2C7{X: 3, Y: 4}
	handf8p2Input       handF8P2  = handF8P2C7{X: 3, Y: 4}
	gomn2p0Input        N2P0      = N2P0_N2P0C1{}
	handn2p0Input       handN2P0  = handN2P0C1{}
	gomn2p1Input        N2P1      = N2P1_N2P1C1{X: 3}
	handn2p1Input       handN2P1  = handN2P1C1{X: 3}
	gomn2p2Input        N2P2      = N2P2_N2P2C1{X: 3, Y: 4}
	handn2p2Input       handN2P2  = handN2P2C1{X: 3, Y: 4}
	gomn4p0Input        N4P0      = N4P0_N4P0C3{}
	handn4p0Input       handN4P0  = handN4P0C3{}
	gomn4p1Input        N4P1      = N4P1_N4P1C3{X: 3}
	handn4p1Input       handN4P1  = handN4P1C3{X: 3}
	gomn4p2Input        N4P2      = N4P2_N4P2C3{X: 3, Y: 4}
	handn4p2Input       handN4P2  = handN4P2C3{X: 3, Y: 4}
	gomn8p0Input        N8P0      = N8P0_N8P0C7{}
	handn8p0Input       handN8P0  = handN8P0C7{}
	gomn8p1Input        N8P1      = N8P1_N8P1C7{X: 3}
	handn8p1Input       handN8P1  = handN8P1C7{X: 3}
	gomn8p2Input        N8P2      = N8P2_N8P2C7{X: 3, Y: 4}
	handn8p2Input       handN8P2  = handN8P2C7{X: 3, Y: 4}
	gomf4p1FirstInput   F4P1      = F4P1_F4P1C0{X: 3}
	handf4p1FirstInput  handF4P1  = handF4P1C0{X: 3}
	gomn8p1FirstInput   N8P1      = N8P1_N8P1C0{X: 3}
	handn8p1FirstInput  handN8P1  = handN8P1C0{X: 3}
	opaqueGomScoref2p0            = scoref2p0
	opaqueHandScoref2p0           = handScoreF2P0
	opaqueGomScoref2p1            = scoref2p1
	opaqueHandScoref2p1           = handScoreF2P1
	opaqueGomScoref2p2            = scoref2p2
	opaqueHandScoref2p2           = handScoreF2P2
	opaqueGomScoref4p0            = scoref4p0
	opaqueHandScoref4p0           = handScoreF4P0
	opaqueGomScoref4p1            = scoref4p1
	opaqueHandScoref4p1           = handScoreF4P1
	opaqueGomScoref4p2            = scoref4p2
	opaqueHandScoref4p2           = handScoreF4P2
	opaqueGomScoref8p0            = scoref8p0
	opaqueHandScoref8p0           = handScoreF8P0
	opaqueGomScoref8p1            = scoref8p1
	opaqueHandScoref8p1           = handScoreF8P1
	opaqueGomScoref8p2            = scoref8p2
	opaqueHandScoref8p2           = handScoreF8P2
	opaqueGomScoren2p0            = scoren2p0
	opaqueHandScoren2p0           = handScoreN2P0
	opaqueGomScoren2p1            = scoren2p1
	opaqueHandScoren2p1           = handScoreN2P1
	opaqueGomScoren2p2            = scoren2p2
	opaqueHandScoren2p2           = handScoreN2P2
	opaqueGomScoren4p0            = scoren4p0
	opaqueHandScoren4p0           = handScoreN4P0
	opaqueGomScoren4p1            = scoren4p1
	opaqueHandScoren4p1           = handScoreN4P1
	opaqueGomScoren4p2            = scoren4p2
	opaqueHandScoren4p2           = handScoreN4P2
	opaqueGomScoren8p0            = scoren8p0
	opaqueHandScoren8p0           = handScoreN8P0
	opaqueGomScoren8p1            = scoren8p1
	opaqueHandScoren8p1           = handScoreN8P1
	opaqueGomScoren8p2            = scoren8p2
	opaqueHandScoren8p2           = handScoreN8P2
	opaqueGomPlus                 = Plus
	opaqueHandPlus                = handPlus
	gomInput            Shape     = Shape_Rect{W: 2, H: 3}
	handInput           handShape = handRect{w: 2, h: 3}
)

var (
	gomf4p1RotateInputs = []F4P1{
		F4P1_F4P1C0{X: 3}, F4P1_F4P1C1{X: 3}, F4P1_F4P1C2{X: 3}, F4P1_F4P1C3{X: 3},
	}
	handf4p1RotateInputs = []handF4P1{
		handF4P1C0{X: 3}, handF4P1C1{X: 3}, handF4P1C2{X: 3}, handF4P1C3{X: 3},
	}
	gomn8p1RotateInputs = []N8P1{
		N8P1_N8P1C0{X: 3}, N8P1_N8P1C1{X: 3}, N8P1_N8P1C2{X: 3}, N8P1_N8P1C3{X: 3},
		N8P1_N8P1C4{X: 3}, N8P1_N8P1C5{X: 3}, N8P1_N8P1C6{X: 3}, N8P1_N8P1C7{X: 3},
	}
	handn8p1RotateInputs = []handN8P1{
		handN8P1C0{X: 3}, handN8P1C1{X: 3}, handN8P1C2{X: 3}, handN8P1C3{X: 3},
		handN8P1C4{X: 3}, handN8P1C5{X: 3}, handN8P1C6{X: 3}, handN8P1C7{X: 3},
	}
)

// inputCasePattern is a deterministic shuffled constructor sequence. It
// varies branch input without paying a PRNG in the measured loop.
var inputCasePattern [64]int

func init() {
	x := uint32(1)
	for i := range inputCasePattern {
		x = x*1664525 + 1013904223
		inputCasePattern[i] = int(x >> 29)
	}
}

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

func BenchmarkInlineBoundary(b *testing.B) {
	b.Run("gom/direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = scoref2p1(gomf2p1Input)
		}
	})
	b.Run("gom/opaque", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref2p1(gomf2p1Input)
		}
	})
	b.Run("handwritten/direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = handScoreF2P1(handf2p1Input)
		}
	})
	b.Run("handwritten/opaque", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref2p1(handf2p1Input)
		}
	})
	b.Run("gom/f4p1/direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = scoref4p1(gomf4p1Input)
		}
	})
	b.Run("gom/f4p1/opaque", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref4p1(gomf4p1Input)
		}
	})
	b.Run("handwritten/f4p1/direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = handScoreF4P1(handf4p1Input)
		}
	})
	b.Run("handwritten/f4p1/opaque", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref4p1(handf4p1Input)
		}
	})
	b.Run("gom/n8p1/direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = scoren8p1(gomn8p1Input)
		}
	})
	b.Run("gom/n8p1/opaque", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren8p1(gomn8p1Input)
		}
	})
	b.Run("handwritten/n8p1/direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = handScoreN8P1(handn8p1Input)
		}
	})
	b.Run("handwritten/n8p1/opaque", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren8p1(handn8p1Input)
		}
	})
}

func BenchmarkWitnessProjection(b *testing.B) {
	type pair struct {
		name  string
		lazy  func(int64) any
		eager func(int64) any
	}
	pairs := []pair{
		{"w1", func(n int64) any { return buildlazyw1(n) }, func(n int64) any { return buildeagerw1(n) }},
		{"w4", func(n int64) any { return buildlazyw4(n) }, func(n int64) any { return buildeagerw4(n) }},
		{"w8", func(n int64) any { return buildlazyw8(n) }, func(n int64) any { return buildeagerw8(n) }},
	}
	for _, depth := range []int64{8, 32, 128} {
		for _, pair := range pairs {
			b.Run(pair.name+"/lazy/"+itoa(depth), func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					sinkAny = pair.lazy(depth)
				}
			})
			b.Run(pair.name+"/eager/"+itoa(depth), func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					sinkAny = pair.eager(depth)
				}
			})
		}
	}
}

func BenchmarkMatchMatrix(b *testing.B) {
	b.Run("gom/f2p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref2p0(gomf2p0Input)
		}
	})
	b.Run("handwritten/f2p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref2p0(handf2p0Input)
		}
	})
	b.Run("gom/f2p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref2p1(gomf2p1Input)
		}
	})
	b.Run("handwritten/f2p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref2p1(handf2p1Input)
		}
	})
	b.Run("gom/f2p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref2p2(gomf2p2Input)
		}
	})
	b.Run("handwritten/f2p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref2p2(handf2p2Input)
		}
	})
	b.Run("gom/f4p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref4p0(gomf4p0Input)
		}
	})
	b.Run("handwritten/f4p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref4p0(handf4p0Input)
		}
	})
	b.Run("gom/f4p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref4p1(gomf4p1Input)
		}
	})
	b.Run("handwritten/f4p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref4p1(handf4p1Input)
		}
	})
	b.Run("gom/f4p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref4p2(gomf4p2Input)
		}
	})
	b.Run("handwritten/f4p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref4p2(handf4p2Input)
		}
	})
	b.Run("gom/f8p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref8p0(gomf8p0Input)
		}
	})
	b.Run("handwritten/f8p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref8p0(handf8p0Input)
		}
	})
	b.Run("gom/f8p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref8p1(gomf8p1Input)
		}
	})
	b.Run("handwritten/f8p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref8p1(handf8p1Input)
		}
	})
	b.Run("gom/f8p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref8p2(gomf8p2Input)
		}
	})
	b.Run("handwritten/f8p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref8p2(handf8p2Input)
		}
	})
	b.Run("gom/n2p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren2p0(gomn2p0Input)
		}
	})
	b.Run("handwritten/n2p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren2p0(handn2p0Input)
		}
	})
	b.Run("gom/n2p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren2p1(gomn2p1Input)
		}
	})
	b.Run("handwritten/n2p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren2p1(handn2p1Input)
		}
	})
	b.Run("gom/n2p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren2p2(gomn2p2Input)
		}
	})
	b.Run("handwritten/n2p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren2p2(handn2p2Input)
		}
	})
	b.Run("gom/n4p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren4p0(gomn4p0Input)
		}
	})
	b.Run("handwritten/n4p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren4p0(handn4p0Input)
		}
	})
	b.Run("gom/n4p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren4p1(gomn4p1Input)
		}
	})
	b.Run("handwritten/n4p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren4p1(handn4p1Input)
		}
	})
	b.Run("gom/n4p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren4p2(gomn4p2Input)
		}
	})
	b.Run("handwritten/n4p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren4p2(handn4p2Input)
		}
	})
	b.Run("gom/n8p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren8p0(gomn8p0Input)
		}
	})
	b.Run("handwritten/n8p0", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren8p0(handn8p0Input)
		}
	})
	b.Run("gom/n8p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren8p1(gomn8p1Input)
		}
	})
	b.Run("handwritten/n8p1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren8p1(handn8p1Input)
		}
	})
	b.Run("gom/n8p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren8p2(gomn8p2Input)
		}
	})
	b.Run("handwritten/n8p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren8p2(handn8p2Input)
		}
	})
}

func BenchmarkMatchInput(b *testing.B) {
	b.Run("gom/f4p1first", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref4p1(gomf4p1FirstInput)
		}
	})
	b.Run("handwritten/f4p1first", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref4p1(handf4p1FirstInput)
		}
	})
	b.Run("gom/f4p1last", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref4p1(gomf4p1Input)
		}
	})
	b.Run("handwritten/f4p1last", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref4p1(handf4p1Input)
		}
	})
	b.Run("gom/f4p1rotate", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoref4p1(gomf4p1RotateInputs[inputCasePattern[i&63]&3])
		}
	})
	b.Run("handwritten/f4p1rotate", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoref4p1(handf4p1RotateInputs[inputCasePattern[i&63]&3])
		}
	})
	b.Run("gom/n8p1first", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren8p1(gomn8p1FirstInput)
		}
	})
	b.Run("handwritten/n8p1first", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren8p1(handn8p1FirstInput)
		}
	})
	b.Run("gom/n8p1last", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren8p1(gomn8p1Input)
		}
	})
	b.Run("handwritten/n8p1last", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren8p1(handn8p1Input)
		}
	})
	b.Run("gom/n8p1rotate", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueGomScoren8p1(gomn8p1RotateInputs[inputCasePattern[i&63]])
		}
	})
	b.Run("handwritten/n8p1rotate", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkI64 = opaqueHandScoren8p1(handn8p1RotateInputs[inputCasePattern[i&63]])
		}
	})
}

func BenchmarkMatchAllocation(b *testing.B) {
	b.Run("gom/f8p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v := F8P2_F8P2C7{X: int64(i), Y: 4}
			sinkI64 = opaqueGomScoref8p2(v)
		}
	})
	b.Run("handwritten/f8p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v := handF8P2C7{X: int64(i), Y: 4}
			sinkI64 = opaqueHandScoref8p2(v)
		}
	})
	b.Run("gom/n8p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v := N8P2_N8P2C7{X: int64(i), Y: 4}
			sinkI64 = opaqueGomScoren8p2(v)
		}
	})
	b.Run("handwritten/n8p2", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v := handN8P2C7{X: int64(i), Y: 4}
			sinkI64 = opaqueHandScoren8p2(v)
		}
	})
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

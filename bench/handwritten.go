package bench

// handAdd and handPlus are the handwritten counterparts of the Gom
// dispatch pair. handPlus is intentionally the idiomatic one-closure
// curried form; comparing it with generated plus isolates adapter cost
// without comparing different arithmetic.
func handAdd(x, y int64) int64 { return x + y }

func handPlus(x int64) func(int64) int64 {
	return func(y int64) int64 { return handAdd(x, y) }
}

type handShape interface{ isHandShape() }

type handCircle struct{ radius float64 }
type handRect struct{ w, h float64 }
type handEmpty struct{}

func (handCircle) isHandShape() {}
func (handRect) isHandShape()   {}
func (handEmpty) isHandShape()  {}

func handArea(s handShape) float64 {
	switch s := s.(type) {
	case handCircle:
		return 3.14159 * s.radius * s.radius
	case handRect:
		return s.w * s.h
	case handEmpty:
		return 0
	default:
		panic("unreachable")
	}
}

// handBuild mirrors the generated loop shape of Build. The pair keeps
// allocation count and slice growth policy comparable instead of
// replacing the benchmark with a different preallocated algorithm.
func handBuild(n int64) []int64 {
	var out []int64
	for {
		if n == 0 {
			return out
		}
		out = append(out, n)
		n--
	}
}

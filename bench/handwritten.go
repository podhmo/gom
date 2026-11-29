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

type handNestedADT interface{ isHandNestedADT() }

type handNest0 struct{}
type handNest1 struct{ Z int64 }

func (handNest0) isHandNestedADT() {}
func (handNest1) isHandNestedADT() {}

var handBenchNested handNestedADT = handNest1{Z: 7}

type handF2P0 interface{ ishandF2P0() }

type handF2P0C0 struct{}

func (handF2P0C0) ishandF2P0() {}

type handF2P0C1 struct{}

func (handF2P0C1) ishandF2P0() {}

func handScoreF2P0(v handF2P0) int64 {
	switch v.(type) {
	case handF2P0C0:
		return 0
	case handF2P0C1:
		return 1
	default:
		panic("unreachable")
	}
}

type handF2P1 interface{ ishandF2P1() }

type handF2P1C0 struct{ X int64 }

func (handF2P1C0) ishandF2P1() {}

type handF2P1C1 struct{ X int64 }

func (handF2P1C1) ishandF2P1() {}

func handScoreF2P1(v handF2P1) int64 {
	switch v := v.(type) {
	case handF2P1C0:
		return v.X + 0
	case handF2P1C1:
		return v.X + 1
	default:
		panic("unreachable")
	}
}

type handF2P2 interface{ ishandF2P2() }

type handF2P2C0 struct{ X, Y int64 }

func (handF2P2C0) ishandF2P2() {}

type handF2P2C1 struct{ X, Y int64 }

func (handF2P2C1) ishandF2P2() {}

func handScoreF2P2(v handF2P2) int64 {
	switch v := v.(type) {
	case handF2P2C0:
		return v.X + v.Y + 0
	case handF2P2C1:
		return v.X + v.Y + 1
	default:
		panic("unreachable")
	}
}

type handF4P0 interface{ ishandF4P0() }

type handF4P0C0 struct{}

func (handF4P0C0) ishandF4P0() {}

type handF4P0C1 struct{}

func (handF4P0C1) ishandF4P0() {}

type handF4P0C2 struct{}

func (handF4P0C2) ishandF4P0() {}

type handF4P0C3 struct{}

func (handF4P0C3) ishandF4P0() {}

func handScoreF4P0(v handF4P0) int64 {
	switch v.(type) {
	case handF4P0C0:
		return 0
	case handF4P0C1:
		return 1
	case handF4P0C2:
		return 2
	case handF4P0C3:
		return 3
	default:
		panic("unreachable")
	}
}

type handF4P1 interface{ ishandF4P1() }

type handF4P1C0 struct{ X int64 }

func (handF4P1C0) ishandF4P1() {}

type handF4P1C1 struct{ X int64 }

func (handF4P1C1) ishandF4P1() {}

type handF4P1C2 struct{ X int64 }

func (handF4P1C2) ishandF4P1() {}

type handF4P1C3 struct{ X int64 }

func (handF4P1C3) ishandF4P1() {}

func handScoreF4P1(v handF4P1) int64 {
	switch v := v.(type) {
	case handF4P1C0:
		return v.X + 0
	case handF4P1C1:
		return v.X + 1
	case handF4P1C2:
		return v.X + 2
	case handF4P1C3:
		return v.X + 3
	default:
		panic("unreachable")
	}
}

type handF4P2 interface{ ishandF4P2() }

type handF4P2C0 struct{ X, Y int64 }

func (handF4P2C0) ishandF4P2() {}

type handF4P2C1 struct{ X, Y int64 }

func (handF4P2C1) ishandF4P2() {}

type handF4P2C2 struct{ X, Y int64 }

func (handF4P2C2) ishandF4P2() {}

type handF4P2C3 struct{ X, Y int64 }

func (handF4P2C3) ishandF4P2() {}

func handScoreF4P2(v handF4P2) int64 {
	switch v := v.(type) {
	case handF4P2C0:
		return v.X + v.Y + 0
	case handF4P2C1:
		return v.X + v.Y + 1
	case handF4P2C2:
		return v.X + v.Y + 2
	case handF4P2C3:
		return v.X + v.Y + 3
	default:
		panic("unreachable")
	}
}

type handF8P0 interface{ ishandF8P0() }

type handF8P0C0 struct{}

func (handF8P0C0) ishandF8P0() {}

type handF8P0C1 struct{}

func (handF8P0C1) ishandF8P0() {}

type handF8P0C2 struct{}

func (handF8P0C2) ishandF8P0() {}

type handF8P0C3 struct{}

func (handF8P0C3) ishandF8P0() {}

type handF8P0C4 struct{}

func (handF8P0C4) ishandF8P0() {}

type handF8P0C5 struct{}

func (handF8P0C5) ishandF8P0() {}

type handF8P0C6 struct{}

func (handF8P0C6) ishandF8P0() {}

type handF8P0C7 struct{}

func (handF8P0C7) ishandF8P0() {}

func handScoreF8P0(v handF8P0) int64 {
	switch v.(type) {
	case handF8P0C0:
		return 0
	case handF8P0C1:
		return 1
	case handF8P0C2:
		return 2
	case handF8P0C3:
		return 3
	case handF8P0C4:
		return 4
	case handF8P0C5:
		return 5
	case handF8P0C6:
		return 6
	case handF8P0C7:
		return 7
	default:
		panic("unreachable")
	}
}

type handF8P1 interface{ ishandF8P1() }

type handF8P1C0 struct{ X int64 }

func (handF8P1C0) ishandF8P1() {}

type handF8P1C1 struct{ X int64 }

func (handF8P1C1) ishandF8P1() {}

type handF8P1C2 struct{ X int64 }

func (handF8P1C2) ishandF8P1() {}

type handF8P1C3 struct{ X int64 }

func (handF8P1C3) ishandF8P1() {}

type handF8P1C4 struct{ X int64 }

func (handF8P1C4) ishandF8P1() {}

type handF8P1C5 struct{ X int64 }

func (handF8P1C5) ishandF8P1() {}

type handF8P1C6 struct{ X int64 }

func (handF8P1C6) ishandF8P1() {}

type handF8P1C7 struct{ X int64 }

func (handF8P1C7) ishandF8P1() {}

func handScoreF8P1(v handF8P1) int64 {
	switch v := v.(type) {
	case handF8P1C0:
		return v.X + 0
	case handF8P1C1:
		return v.X + 1
	case handF8P1C2:
		return v.X + 2
	case handF8P1C3:
		return v.X + 3
	case handF8P1C4:
		return v.X + 4
	case handF8P1C5:
		return v.X + 5
	case handF8P1C6:
		return v.X + 6
	case handF8P1C7:
		return v.X + 7
	default:
		panic("unreachable")
	}
}

type handF8P2 interface{ ishandF8P2() }

type handF8P2C0 struct{ X, Y int64 }

func (handF8P2C0) ishandF8P2() {}

type handF8P2C1 struct{ X, Y int64 }

func (handF8P2C1) ishandF8P2() {}

type handF8P2C2 struct{ X, Y int64 }

func (handF8P2C2) ishandF8P2() {}

type handF8P2C3 struct{ X, Y int64 }

func (handF8P2C3) ishandF8P2() {}

type handF8P2C4 struct{ X, Y int64 }

func (handF8P2C4) ishandF8P2() {}

type handF8P2C5 struct{ X, Y int64 }

func (handF8P2C5) ishandF8P2() {}

type handF8P2C6 struct{ X, Y int64 }

func (handF8P2C6) ishandF8P2() {}

type handF8P2C7 struct{ X, Y int64 }

func (handF8P2C7) ishandF8P2() {}

func handScoreF8P2(v handF8P2) int64 {
	switch v := v.(type) {
	case handF8P2C0:
		return v.X + v.Y + 0
	case handF8P2C1:
		return v.X + v.Y + 1
	case handF8P2C2:
		return v.X + v.Y + 2
	case handF8P2C3:
		return v.X + v.Y + 3
	case handF8P2C4:
		return v.X + v.Y + 4
	case handF8P2C5:
		return v.X + v.Y + 5
	case handF8P2C6:
		return v.X + v.Y + 6
	case handF8P2C7:
		return v.X + v.Y + 7
	default:
		panic("unreachable")
	}
}

type handN2P0 interface{ ishandN2P0() }

type handN2P0C0 struct{}

func (handN2P0C0) ishandN2P0() {}

type handN2P0C1 struct{}

func (handN2P0C1) ishandN2P0() {}

func handScoreN2P0(v handN2P0) int64 {
	switch v.(type) {
	case handN2P0C0:
		return 0
	case handN2P0C1:
		var base int64 = 1
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

type handN2P1 interface{ ishandN2P1() }

type handN2P1C0 struct{ X int64 }

func (handN2P1C0) ishandN2P1() {}

type handN2P1C1 struct{ X int64 }

func (handN2P1C1) ishandN2P1() {}

func handScoreN2P1(v handN2P1) int64 {
	switch v := v.(type) {
	case handN2P1C0:
		return v.X + 0
	case handN2P1C1:
		var base int64 = v.X + 1
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

type handN2P2 interface{ ishandN2P2() }

type handN2P2C0 struct{ X, Y int64 }

func (handN2P2C0) ishandN2P2() {}

type handN2P2C1 struct{ X, Y int64 }

func (handN2P2C1) ishandN2P2() {}

func handScoreN2P2(v handN2P2) int64 {
	switch v := v.(type) {
	case handN2P2C0:
		return v.X + v.Y + 0
	case handN2P2C1:
		var base int64 = v.X + v.Y + 1
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

type handN4P0 interface{ ishandN4P0() }

type handN4P0C0 struct{}

func (handN4P0C0) ishandN4P0() {}

type handN4P0C1 struct{}

func (handN4P0C1) ishandN4P0() {}

type handN4P0C2 struct{}

func (handN4P0C2) ishandN4P0() {}

type handN4P0C3 struct{}

func (handN4P0C3) ishandN4P0() {}

func handScoreN4P0(v handN4P0) int64 {
	switch v.(type) {
	case handN4P0C0:
		return 0
	case handN4P0C1:
		return 1
	case handN4P0C2:
		return 2
	case handN4P0C3:
		var base int64 = 3
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

type handN4P1 interface{ ishandN4P1() }

type handN4P1C0 struct{ X int64 }

func (handN4P1C0) ishandN4P1() {}

type handN4P1C1 struct{ X int64 }

func (handN4P1C1) ishandN4P1() {}

type handN4P1C2 struct{ X int64 }

func (handN4P1C2) ishandN4P1() {}

type handN4P1C3 struct{ X int64 }

func (handN4P1C3) ishandN4P1() {}

func handScoreN4P1(v handN4P1) int64 {
	switch v := v.(type) {
	case handN4P1C0:
		return v.X + 0
	case handN4P1C1:
		return v.X + 1
	case handN4P1C2:
		return v.X + 2
	case handN4P1C3:
		var base int64 = v.X + 3
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

type handN4P2 interface{ ishandN4P2() }

type handN4P2C0 struct{ X, Y int64 }

func (handN4P2C0) ishandN4P2() {}

type handN4P2C1 struct{ X, Y int64 }

func (handN4P2C1) ishandN4P2() {}

type handN4P2C2 struct{ X, Y int64 }

func (handN4P2C2) ishandN4P2() {}

type handN4P2C3 struct{ X, Y int64 }

func (handN4P2C3) ishandN4P2() {}

func handScoreN4P2(v handN4P2) int64 {
	switch v := v.(type) {
	case handN4P2C0:
		return v.X + v.Y + 0
	case handN4P2C1:
		return v.X + v.Y + 1
	case handN4P2C2:
		return v.X + v.Y + 2
	case handN4P2C3:
		var base int64 = v.X + v.Y + 3
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

type handN8P0 interface{ ishandN8P0() }

type handN8P0C0 struct{}

func (handN8P0C0) ishandN8P0() {}

type handN8P0C1 struct{}

func (handN8P0C1) ishandN8P0() {}

type handN8P0C2 struct{}

func (handN8P0C2) ishandN8P0() {}

type handN8P0C3 struct{}

func (handN8P0C3) ishandN8P0() {}

type handN8P0C4 struct{}

func (handN8P0C4) ishandN8P0() {}

type handN8P0C5 struct{}

func (handN8P0C5) ishandN8P0() {}

type handN8P0C6 struct{}

func (handN8P0C6) ishandN8P0() {}

type handN8P0C7 struct{}

func (handN8P0C7) ishandN8P0() {}

func handScoreN8P0(v handN8P0) int64 {
	switch v.(type) {
	case handN8P0C0:
		return 0
	case handN8P0C1:
		return 1
	case handN8P0C2:
		return 2
	case handN8P0C3:
		return 3
	case handN8P0C4:
		return 4
	case handN8P0C5:
		return 5
	case handN8P0C6:
		return 6
	case handN8P0C7:
		var base int64 = 7
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

type handN8P1 interface{ ishandN8P1() }

type handN8P1C0 struct{ X int64 }

func (handN8P1C0) ishandN8P1() {}

type handN8P1C1 struct{ X int64 }

func (handN8P1C1) ishandN8P1() {}

type handN8P1C2 struct{ X int64 }

func (handN8P1C2) ishandN8P1() {}

type handN8P1C3 struct{ X int64 }

func (handN8P1C3) ishandN8P1() {}

type handN8P1C4 struct{ X int64 }

func (handN8P1C4) ishandN8P1() {}

type handN8P1C5 struct{ X int64 }

func (handN8P1C5) ishandN8P1() {}

type handN8P1C6 struct{ X int64 }

func (handN8P1C6) ishandN8P1() {}

type handN8P1C7 struct{ X int64 }

func (handN8P1C7) ishandN8P1() {}

func handScoreN8P1(v handN8P1) int64 {
	switch v := v.(type) {
	case handN8P1C0:
		return v.X + 0
	case handN8P1C1:
		return v.X + 1
	case handN8P1C2:
		return v.X + 2
	case handN8P1C3:
		return v.X + 3
	case handN8P1C4:
		return v.X + 4
	case handN8P1C5:
		return v.X + 5
	case handN8P1C6:
		return v.X + 6
	case handN8P1C7:
		var base int64 = v.X + 7
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

type handN8P2 interface{ ishandN8P2() }

type handN8P2C0 struct{ X, Y int64 }

func (handN8P2C0) ishandN8P2() {}

type handN8P2C1 struct{ X, Y int64 }

func (handN8P2C1) ishandN8P2() {}

type handN8P2C2 struct{ X, Y int64 }

func (handN8P2C2) ishandN8P2() {}

type handN8P2C3 struct{ X, Y int64 }

func (handN8P2C3) ishandN8P2() {}

type handN8P2C4 struct{ X, Y int64 }

func (handN8P2C4) ishandN8P2() {}

type handN8P2C5 struct{ X, Y int64 }

func (handN8P2C5) ishandN8P2() {}

type handN8P2C6 struct{ X, Y int64 }

func (handN8P2C6) ishandN8P2() {}

type handN8P2C7 struct{ X, Y int64 }

func (handN8P2C7) ishandN8P2() {}

func handScoreN8P2(v handN8P2) int64 {
	switch v := v.(type) {
	case handN8P2C0:
		return v.X + v.Y + 0
	case handN8P2C1:
		return v.X + v.Y + 1
	case handN8P2C2:
		return v.X + v.Y + 2
	case handN8P2C3:
		return v.X + v.Y + 3
	case handN8P2C4:
		return v.X + v.Y + 4
	case handN8P2C5:
		return v.X + v.Y + 5
	case handN8P2C6:
		return v.X + v.Y + 6
	case handN8P2C7:
		var base int64 = v.X + v.Y + 7
		switch n := handBenchNested.(type) {
		case handNest0:
			return base + 0
		case handNest1:
			return base + n.Z
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

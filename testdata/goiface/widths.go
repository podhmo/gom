package goiface

// Single-method interfaces exercising the @method width-exact
// conformance check one position at a time.

// WidthPutSlice — a slice element emits through goType, where both
// Int and Int64 spell int64: either spelling conforms.
type WidthPutSlice interface {
	Put(xs []int64) int64
}

// WidthPair — a fallible tuple return spreads over the leading raw
// results: each element width checks positionally.
type WidthPair interface {
	Pair() (int64, int64, error)
}

// WidthIntElem — a nested raw int element: no container spelling
// emits []int, so the interface is not implementable and
// conformance must fail rather than pass a wrong method set.
type WidthIntElem interface {
	Take(xs []int) int
}

// WidthUint — a root raw uint position wants the gom Uint spelling;
// the method boundary converts between uint and the inner uint64.
type WidthUint interface {
	Put(x uint) uint
}

// WidthUintPair — root raw uint64 positions want Uint64.
type WidthUintPair interface {
	Pair() (uint64, uint64, error)
}

// WidthUintElem — nested raw uint is inexpressible, like nested raw int.
type WidthUintElem interface {
	Take(xs []uint) uint
}

// ResultShape exercises the hand-written methods of builtin Result's
// struct representation.
type ResultShape interface {
	IsOk() bool
	Unwrap() (int64, error)
}

// ApplyUint exercises a raw uint callback parameter in the Go→Gom direction.
func ApplyUint(f func(uint) uint, x uint) uint { return f(x) }

// UintFn exercises a raw uint callback result in the Gom→Go direction.
func UintFn() func(uint) uint { return func(x uint) uint { return x + 1 } }

// ListHead exercises the hand-written methods of builtin List's
// named slice representation.
type ListHead interface {
	Head() int64
}

// VariadicPut is impossible for a Gom @method: variadicness is part
// of the Go method type even though the final parameter is a slice.
type VariadicPut interface {
	Put(xs ...int64)
}

// RuneShape exercises Go's rune/int32 alias identity.
type RuneShape interface {
	Put(x rune) rune
}

// ArrayShape exercises Array's slice representation.
type ArrayShape interface {
	Put(xs []int64) []int64
}

// FnShape exercises a unary Gom function against the identical Go
// function type.
type FnShape interface {
	Apply(f func(int64) int64)
}

// FlatFn2Shape exercises codegen's flattened representation of a
// multi-arrow @method parameter.
type FlatFn2Shape interface {
	Apply(f func(int64, int64) int64)
}

// CurriedFn2Shape is dynamically different from FlatFn2Shape: the
// function itself returns a function.
type CurriedFn2Shape interface {
	Apply(f func(int64) func(int64) int64)
}

// CurriedFnResultShape exercises the curried representation of a
// multi-arrow function in a method result.
type CurriedFnResultShape interface {
	Make() func(int64) func(int64) int64
}

// FlatFnResultShape is the flattened result shape that a curried
// @method result must not satisfy.
type FlatFnResultShape interface {
	Make() func(int64, int64) int64
}

// NamedFn is a defined func type. Go method identity does not erase
// it to the underlying func spelling.
type NamedFn func(int64)

type NamedFnShape interface {
	Apply(f NamedFn)
}

// GoGreeter is a named concrete Go type with a pointer method.
type GoGreeter struct{}

func (*GoGreeter) String() string { return "go" }

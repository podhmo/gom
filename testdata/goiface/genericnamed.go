package goiface

// GSignal, Holder, and Element exercise instantiated generic named Go
// types across constructor results, struct fields, callbacks, methods,
// and generic method constraints.
type GSignal[T any] struct{ value T }

func NewGSignal[T comparable](v T) *GSignal[T] { return &GSignal[T]{value: v} }

func (s *GSignal[T]) Get() T { return s.value }

func (s *GSignal[T]) Set(v T) { s.value = v }

type Holder[T any] struct {
	Current *GSignal[T]
	Read    func(*GSignal[T]) T
}

func CallWithGSignal[T comparable](s *GSignal[T], read func(*GSignal[T]) T) T {
	return read(s)
}

type StringValue interface {
	~string | *GSignal[string]
}

type Element struct{}

func (e Element) Label[V StringValue](v V) Element { return e }

// Default carries its type parameter only in the result, so generated
// calls must instantiate the method explicitly.
func (e Element) Default[V StringValue]() V {
	var v V
	return v
}

type OrderedGSignal[T comparable] struct{ value T }

// GPair exercises declared-order substitution for a multi-parameter
// instantiated named type.
type GPair[A any, B any] struct {
	First  A
	Second B
}

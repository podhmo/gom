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

// GItem is the Go-struct element shape behind mygo's bridge.Item use:
// callbacks receive a pointer whose exported field drives the key result.
type GItem struct {
	Name string
}

// ListValue is the mygo ui.For-shaped constraint: a slice, a callback
// giving one, or a signal holding one, with the element type parameter
// mixed into every union term.
type ListValue[T any] interface {
	[]T | func() []T | *GSignal[[]T]
}

func forEachItems[T any, V ListValue[T]](items V) []T {
	switch v := any(items).(type) {
	case []T:
		return v
	case func() []T:
		return v()
	case *GSignal[[]T]:
		return v.Get()
	}
	return nil
}

func ForEach[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(item T)) {
	for _, item := range forEachItems[T](items) {
		_ = key(item)
		row(item)
	}
}

// MapListValue and ApproxListValue stay outside the admitted mixed
// union family: type parameters inside map terms are not part of the
// slice/callback prototype, and approximate mixed terms would reopen
// named-slice backing ownership.
type MapListValue[T any] interface {
	map[string]T | []T
}

func ForMap[T any, V MapListValue[T]](items V) {}

type ApproxListValue[T any] interface {
	~[]T | func() []T
}

func ForApprox[T any, V ApproxListValue[T]](items V) {}

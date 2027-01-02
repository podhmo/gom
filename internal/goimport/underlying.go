package goimport

// Underlying-kind query for the checker's literal range judgment —
// the optional check.UnderlyingSource protocol. A `Go.conv lit : T`
// emits `T(lit)`, a constant conversion at T; when T is a named Go
// type (os.FileMode, time.Duration) the range the literal must fit
// is T's underlying basic type — knowledge only the go/types side
// has, since a *types.Go handle carries just its NamedRef.

import (
	"go/types"

	gt "github.com/podhmo/gom/internal/types"
)

// GoUnderlyingKind reports the basic kind of the underlying type of
// the named Go type behind t, a *types.Go handle the loader minted:
// os.FileMode (the alias of io/fs.FileMode) answers types.Uint32,
// time.Duration types.Int64. ok is false for a non-Go type, an
// instantiated or unknown handle, and a non-basic underlying (a
// struct, an interface) — the literal then judges at its own type.
func (l *Loader) GoUnderlyingKind(t gt.Type) (types.BasicKind, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	g, ok := gt.Chase(t).(*gt.Go)
	if !ok || len(g.Args) != 0 {
		return types.Invalid, false
	}
	n, ok := l.named[g.Ref]
	if !ok {
		return types.Invalid, false
	}
	b, ok := n.Underlying().(*types.Basic)
	if !ok {
		return types.Invalid, false
	}
	return b.Kind(), true
}

// NilableGoRef answers check's NilableSource: whether the named Go
// type behind ref is a method-bearing interface (`net.Error`,
// `io.Reader`, a user interface — error spells `GoError`, not a
// *types.Go, so it never arrives here). It backs `Go.fnN`'s
// derived `(I, error)` view, which wraps the payload in Option
// exactly like the import mapping's own rule (mapping.go).
func (l *Loader) NilableGoRef(ref gt.NamedRef) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	n, ok := l.named[ref]
	return ok && methodIface(n)
}

// NilableUnderlying answers check's NilableSource: whether the
// named Go type behind ref's underlying can hold nil —
// interfaces (empty or method-bearing), slices, maps, channels,
// funcs, and pointers including unsafe.Pointer. This is the
// broader question `Option`'s Gom→Go boundary asks: a named
// `type S []int` result is as nil-able as the slice itself, so
// `Result (Option S) GoError` is honest on the `(S, error)` side.
func (l *Loader) NilableUnderlying(ref gt.NamedRef) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	n, ok := l.named[ref]
	if !ok {
		return false
	}
	switch u := n.Underlying().(type) {
	case *types.Interface, *types.Slice, *types.Map,
		*types.Chan, *types.Signature, *types.Pointer:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	default:
		return false
	}
}

// GoUnderlyingIsPointer reports whether the named Go type behind t has
// pointer underlying. false deliberately covers unknown and non-Go
// handles: callers reject only proven pointer receiver bases and never
// guess that a valid named type is invalid. Generic named types are
// judged at their origin: Go forbids a type parameter as the RHS of a
// defined type declaration, so instantiation cannot turn a non-pointer
// origin underlying into a pointer, nor erase a pointer constructor.
func (l *Loader) GoUnderlyingIsPointer(t gt.Type) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	g, ok := gt.Chase(t).(*gt.Go)
	if !ok {
		return false
	}
	n, ok := l.named[g.Ref]
	if !ok {
		return false
	}
	_, ok = types.Unalias(n).Underlying().(*types.Pointer)
	return ok
}

// GoUnderlyingIsSliceOrArrayPtr reports whether the named Go type
// behind t has a slice or pointer-to-array underlying (`type B []T`,
// `sort.Float64Slice`, `type P *[3]int`) — the emit gate for `Go.conv`'s
// `List`↔named composite (internal/lower/expr.go). The composite
// `T(xs.ToSlice())` copies before the cast; a raw `P(xs)` cast to a
// pointer-to-array would share the List's backing, letting Go writes
// reach a value Gom treats as immutable. A plain array value target
// keeps the raw cast — `A(xs)` copies the array-length prefix itself
// (Go 1.20+) and a prior ToSlice would clone the whole list for
// nothing. A named interface target (json.Token) must keep the raw
// cast so the boxed value's dynamic type stays list.List[T], not []T.
func (l *Loader) GoUnderlyingIsSliceOrArrayPtr(t gt.Type) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	g, ok := gt.Chase(t).(*gt.Go)
	if !ok || len(g.Args) != 0 {
		return false
	}
	n, ok := l.named[g.Ref]
	if !ok {
		return false
	}
	switch u := n.Underlying().(type) {
	case *types.Slice:
		return true
	case *types.Pointer:
		_, ok = u.Elem().(*types.Array)
		return ok
	}
	return false
}

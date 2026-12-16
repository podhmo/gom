package rt

import (
	"fmt"
	"reflect"
	"testing"
)

// InvalidVariant returns the error used when a value of a Gom sum type
// does not hold any of its declared variants. Generated match
// expressions panic with this error rather than panicking with
// "unreachable", because Go callers can produce values that Gom code
// cannot: a nil interface, a zero struct, or a struct with a corrupted
// tag (docs/spec.md section 8.6).
func InvalidVariant(typeName string, v any) error {
	return invalidVariantError{typeName: typeName, value: v}
}

// invalidVariantError keeps the invalid value unformatted until the
// panic is reported. Formatting it eagerly makes the generated match's
// cold default arm expensive enough to exceed Go's inline budget even
// when every live arm is small.
type invalidVariantError struct {
	typeName string
	value    any
}

func (e invalidVariantError) Error() string {
	return fmt.Sprintf("gom: invalid %s value %#v: not a declared variant", e.typeName, e.value)
}

// Todo is the body of the `todo` builtin: a hole that panics when
// reached. The type parameter lets it stand at any result type. The
// optional position is the hole's .gom file:line:col, supplied by
// generated code; keeping it variadic lets already-generated outputs
// and hand-written runtime probes keep compiling.
func Todo[T any](pos ...string) T {
	if len(pos) > 0 && pos[0] != "" {
		panic("gom: todo at " + pos[0])
	}
	panic("gom: todo")
}

// Nil is the body of `Go.nil ()` — the universal nil literal for any
// nil-able type (decision 2026-11-23-nil-spelling). A bare `nil`
// cannot be emitted at an arbitrary type, so the helper returns T's
// zero value, which is nil exactly for the nil-able types check
// admits.
func Nil[T any]() T {
	var z T
	return z
}

// BoxSlice copies a Go slice into a fresh []any, boxing each element —
// the boundary conversion a `..xs` spread into a `...any` variadic
// needs (spec section 8.1 item 4): Go itself cannot splice a []T
// into ...any. The fresh array means the Go callee's writes through
// the slice never reach the operand's backing array, per spec
// section 8.5's copy rule.
func BoxSlice[A any](xs []A) []any {
	out := make([]any, len(xs))
	for i, v := range xs {
		out[i] = v
	}
	return out
}

// Equal is the fallback recipe for Gom's structural `==` (spec
// section 3.3): generated code routes operand types it has no
// per-type comparator for — named Go types, Task, Go.Any — through
// here. Lists, tuples, records and ADTs use compiler-generated
// per-type comparators instead (docs/design.md section 4.9), which
// is what removes reflect.DeepEqual's identical-backing-store
// shortcut from user-visible equality. Equal therefore only has to
// answer for values whose Gom-level recipe does not exist, and its
// reflect.DeepEqual reading is the documented approximation for
// those — including DeepEqual's nil-vs-empty and pointer-shortcut
// quirks, which can still leak through Go-view types.
func Equal(a, b any) bool {
	if reflect.DeepEqual(a, b) {
		return true
	}
	// A nil slice is the empty list per the representation contract
	// (stdlib/list: "the zero value (nil) is the empty list"), and
	// eval's element-wise comparison agrees — but DeepEqual
	// distinguishes nil from non-nil-but-empty, so give the top
	// level a second answer for the Go-view slices that still route
	// here. Nested nil-vs-empty is generated code's job: the
	// element recipe inside a composite comparator is never Equal.
	return bothEmptySlices(a, b)
}

// bothEmptySlices reports whether a and b are two empty slices of
// the same type — the nil-vs-empty reading Equal adds on top of
// reflect.DeepEqual.
func bothEmptySlices(a, b any) bool {
	av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
	if !av.IsValid() || !bv.IsValid() || av.Type() != bv.Type() {
		return false
	}
	return av.Kind() == reflect.Slice && av.Len() == 0 && bv.Len() == 0
}

// Assert is the body of the `assert cond` builtin used in test
// blocks and test helpers. The empty struct result is Gom's Unit,
// so a helper may put the assertion in tail position.
func Assert(t *testing.T, cond bool) struct{} {
	t.Helper()
	if !cond {
		t.Error(AppendAssertionCallers("gom: assertion failed"))
	}
	return struct{}{}
}

// ShowError renders a GoError value inside a generated display
// function — `error("text")`, the evaluator's VGoErr reading, with a
// nil guard for the Go-side zero value. A typed-nil error whose
// Error method panics is caught the way fmt handles it: `%!v`
// panic text instead of crashing the splice.
func ShowError(err error) (out string) {
	if err == nil {
		return "nil"
	}
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprintf("%%!v(PANIC=Error method: %v)", r)
		}
	}()
	return fmt.Sprintf("error(%q)", err.Error())
}

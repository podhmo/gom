package nilable

import (
	"encoding/json"
	"testing"

	"github.com/podhmo/gom/stdlib/result"
)

// Go-side assertions for `Go.nil` (spec 8.7): every nil-able
// signature crosses the boundary as a real Go nil, and a nil
// passed in travels back unchanged.
func TestGoNilOut(t *testing.T) {
	if s := NilSlice(struct{}{}); s != nil {
		t.Fatalf("NilSlice(struct{}{}) = %#v, want nil", s)
	}
	if m := NilMap(struct{}{}); m != nil {
		t.Fatalf("NilMap(struct{}{}) = %#v, want nil", m)
	}
	if a := NilAny(struct{}{}); a != nil {
		t.Fatalf("NilAny(struct{}{}) = %#v, want nil", a)
	}
}

func TestGoSliceEmptyOut(t *testing.T) {
	s := EmptySlice(struct{}{})
	if s == nil {
		t.Fatal("EmptySlice(struct{}{}) = nil, want non-nil empty slice")
	}
	if len(s) != 0 || cap(s) != 0 {
		t.Fatalf("EmptySlice(struct{}{}) len/cap = %d/%d, want 0/0", len(s), cap(s))
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "[]" {
		t.Fatalf("json.Marshal(EmptySlice) = %s, want []", b)
	}
}

func TestGoNilIn(t *testing.T) {
	if s := EchoSlice(nil); s != nil {
		t.Fatalf("EchoSlice(nil) = %#v, want nil", s)
	}
}

func TestGoNilResult(t *testing.T) {
	r := NilResult(struct{}{})
	if r.Tag() != result.ResultTagOk {
		t.Fatalf("NilResult(struct{}{}).Tag() = %v, want Ok", r.Tag())
	}
	if r.Value != nil {
		t.Fatalf("NilResult(struct{}{}).Value = %#v, want nil", r.Value)
	}
}

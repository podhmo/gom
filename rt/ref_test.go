package rt_test

import (
	"testing"

	"github.com/podhmo/gom/rt"
)

// TestRefAsPtr pins the identity contract of the `Ref.as_ptr`
// conversion: writes through either view reach the same cell.
func TestRefAsPtr(t *testing.T) {
	r := rt.RefNew[int64](1)
	p := rt.RefAsPtr(r)
	if p != r {
		t.Fatal("RefAsPtr did not return its input pointer")
	}
	rt.PtrSet(p, 41)
	if got := rt.RefGet(r); got != 41 {
		t.Errorf("RefGet after PtrSet through RefAsPtr = %d, want 41", got)
	}
	rt.RefSet(r, 42)
	if got := rt.PtrGet(p); got != 42 {
		t.Errorf("PtrGet after RefSet = %d, want 42", got)
	}
}

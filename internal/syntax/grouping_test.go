package syntax

import (
	"bytes"
	"testing"
)

func TestGroupingStartsNestedWithComment(t *testing.T) {
	src := []byte("f (// comment\n  ((x)))")
	x := bytes.IndexByte(src, 'x')
	got := GroupingStarts(src, "test.gom")
	want := bytes.IndexByte(src, '(')
	if got[x] != want {
		t.Fatalf("GroupingStarts[x] = %d, want outermost paren %d (map=%v)", got[x], want, got)
	}
}

func TestGroupingStartsLeavesPlainTokenUnmapped(t *testing.T) {
	src := []byte("f x")
	x := bytes.IndexByte(src, 'x')
	if start, ok := GroupingStarts(src, "test.gom")[x]; ok {
		t.Fatalf("plain x mapped to %d, want unmapped", start)
	}
}

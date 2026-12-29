package goimport

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanSliceNonmutating(t *testing.T) {
	dir := t.TempDir()
	src := `package probe

// Store stores items.
//
//gom:slice-nonmutating items
func Store(items []int64) {}

// Pair stores slices.
//
//gom:slice-nonmutating left right
func Pair(left, right []int64, unused int64) {}

// Detached is separated from the directive.
//
//gom:slice-nonmutating items

func Detached(items []int64) {}

// Unknown names fail closed.
//
//gom:slice-nonmutating missing
func Missing(items []int64) {}

// Unnamed parameters cannot be named by the contract.
//
//gom:slice-nonmutating items
func Unnamed([]int64) {}

// Indented directives are not line-leading directives.

  //gom:slice-nonmutating items
func Indented(items []int64) {}

type Box[T any] struct{}

// Set stores items.
//
//gom:slice-nonmutating items
func (b *Box[T]) Set(items []int64) {}
`
	if err := os.WriteFile(filepath.Join(dir, "probe.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := scanSliceNonmutating(dir)
	for key, want := range map[string][]bool{
		"Store":   {true},
		"Pair":    {true, true, false},
		"Box.Set": {true},
	} {
		if len(got[key]) != len(want) {
			t.Fatalf("%s marks = %v, want %v", key, got[key], want)
		}
		for i := range want {
			if got[key][i] != want[i] {
				t.Fatalf("%s marks = %v, want %v", key, got[key], want)
			}
		}
	}
	for _, key := range []string{"Detached", "Missing", "Unnamed", "Indented"} {
		if len(got[key]) != 0 {
			t.Fatalf("%s marks = %v, want none", key, got[key])
		}
	}
}

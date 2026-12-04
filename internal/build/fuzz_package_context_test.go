package build_test

import (
	"strings"
	"testing"
)

// TestPackageContextHarnessSeeds pins the three immutable context modes
// before the fuzz target wires them into the sandbox: valid callers under
// the fixed sibling/dependency/extern APIs must produce no oracle failure.
func TestPackageContextHarnessSeeds(t *testing.T) {
	h := newPackageContextHarness(t)
	for _, mode := range []byte{0, 1, 2} {
		input := packageContextInput(mode)
		if failures, produced := h.check(input); len(failures) != 0 || !produced {
			t.Errorf("mode %d failures (produced %v):\n%s", mode, produced, strings.Join(failures, "\n"))
		}
	}
}

func TestPackageContextRejectsOutOfScopeMutation(t *testing.T) {
	input := append([]byte{2}, []byte("package m\n\n@extern\nfn missing () -> Int\n")...)
	if !packageContextOutOfScope(input) {
		t.Fatal("mutable caller declaring @extern was not marked out of scope")
	}
}

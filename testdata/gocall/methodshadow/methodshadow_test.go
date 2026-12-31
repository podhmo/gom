package methodshadow

import "testing"

// The user-declared Result/List spellings remain nominal in the Go
// method surface. Before the identity-based builtin checks, codegen
// treated them as the builtin representations and produced methods
// whose bodies did not type-check.
func TestShadowedBuiltinNamesRemainNominal(t *testing.T) {
	x := X(1)
	_ = x.Probe()
	_ = x.Items()
	_ = Probe(x, struct{}{})
	_ = Items(x, struct{}{})
}

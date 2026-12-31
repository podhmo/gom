package methodunitshadow

import "testing"

// The user-declared Unit spelling is nominal. A builtin Result payload
// using it must stay a (Unit, error) method result rather than collapse
// to the builtin Unit bare-error shape.
func TestShadowedUnitResultRemainsNominal(t *testing.T) {
	x := X(1)
	if v, err := x.UnitResult(0); err != nil || v != Unit(1) {
		panic("shadowed Unit result was rewritten as builtin Unit")
	}
}

package fraction

// gcdImpl is the handwritten implementation backing the one @extern
// declaration in fraction.gom. It is valid Go even before generated
// files exist because it depends only on builtin types.
func gcdImpl(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		return 1
	}
	return a
}

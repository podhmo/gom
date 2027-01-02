package surface

// Backing is the handwritten backing required by the @extern fixture row.
func Backing(x int64) int64 { return x }

// Shim is intentionally additive: no .gom declaration owns it.
func Shim() string { return "shim" }

type ShimType struct{}

// Extra is an additive handwritten receiver method.
func (ShimType) Extra() string { return "extra" }

const ShimConst = "x"

var ShimVar = "y"

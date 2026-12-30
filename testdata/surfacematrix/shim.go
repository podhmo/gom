package surface

// Backing is the handwritten backing required by the @extern fixture row.
func Backing(x int64) int64 { return x }

// Shim is intentionally additive: no .gom declaration owns it.
func Shim() string { return "shim" }

type ShimType struct{}

const ShimConst = "x"

var ShimVar = "y"

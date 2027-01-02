package pointertypes

// NamedPtr is a valid named Go type declaration whose underlying type is
// a pointer. Go permits the type declaration itself but rejects methods
// on it or on another defined type with the same underlying pointer.
type NamedPtr *int

// NamedInt is a valid named scalar underlying: a one-field Gom record
// over it may carry methods.
type NamedInt int

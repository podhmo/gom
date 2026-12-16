package goiface

import (
	"net/http"
	"sort"
)

// Float64s is a method-less named slice — the narrowest conversion
// shape this feature admits.
type Float64s []float64

// StringMap is a method-less named map.
type StringMap map[string][]string

// BearingFloats is a method-bearing named slice — the extern signature
// view must apply the same collection equivalence as ordinary value
// positions instead of special-casing method-less types.
type BearingFloats []float64

// Len keeps BearingFloats method-bearing without importing a larger
// interface-shaped fixture.
func (xs BearingFloats) Len() int { return len(xs) }

// MakeRawBearingFloats returns the raw underlying of BearingFloats.
func MakeRawBearingFloats() []float64 { return []float64{} }

// TakeBearingFloats consumes a method-bearing named slice.
func TakeBearingFloats(xs BearingFloats) int64 { return int64(len(xs)) }

// TakeFloat64s consumes a method-less named slice.
func TakeFloat64s(xs Float64s) int64 { return int64(len(xs)) }

// TakeStringMap consumes a method-less named map.
func TakeStringMap(m StringMap) int64 { return int64(len(m)) }

// TakeSortFloats consumes a method-bearing named slice at a Go-call
// boundary — the unnamed empty literal must materialize as
// sort.Float64Slice, not merely as []float64.
func TakeSortFloats(xs sort.Float64Slice) int64 { return int64(len(xs)) }

// TakeHeader is the same boundary shape for a named map type.
func TakeHeader(h http.Header) int64 { return int64(len(h)) }

// MakeRawFloats returns an unnamed slice that a Gom caller may use at
// a named-collection result position.
func MakeRawFloats() []float64 { return []float64{} }

// MakeRawHeader returns an unnamed map that a Gom caller may use at a
// named-collection result position.
func MakeRawHeader() map[string][]string { return map[string][]string{} }

// MutateFloat64s mutates a method-less named slice in place. It is the
// Unit-result shape the copied-List lint warns about.
func MutateFloat64s(xs Float64s) {
	if len(xs) != 0 {
		xs[0] = 99
	}
}

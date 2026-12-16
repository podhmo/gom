package build_test

import (
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/diag"
)

// Unnamed Go collections implicitly convert to named collection
// types at the value positions Go's assignability rules cover. The
// generated conversion must preserve the named type — including
// method-bearing collection types such as sort.Float64Slice and
// http.Header — and the reverse direction must produce the raw
// collection spelling.
func TestNamedCollectionImplicitConversionRuns(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: %.2fs on last run, skipping in short mode", 0.4)
	}

	t.Parallel()

	src := `package main

import go "net/http"
import go "sort"
import go "github.com/podhmo/gom/testdata/goiface"

fn empty_float_slice () -> sort.Float64Slice = Go.Slice.empty ()

fn empty_header () -> http.Header = Go.Map.make ()

fn as_raw_slice (xs: sort.Float64Slice) -> Go.Slice Float = xs

fn as_raw_map (h: http.Header) -> Go.Map String (Go.Slice String) = h

fn take_go_slice () -> Int = goiface.TakeSortFloats (Go.Slice.empty ())

fn take_go_map () -> Int = goiface.TakeHeader (Go.Map.make ())

fn return_named_map () -> http.Header = goiface.MakeRawHeader ()

fn return_named_floats () -> sort.Float64Slice = goiface.MakeRawFloats ()

fn take_imported_floats () -> Int = goiface.TakeSortFloats (goiface.MakeRawFloats ())

fn copied_mutation () -> List Float = {
  let xs = [2.0, 1.0]
  goiface.MutateFloat64s xs
  xs
}
`
	r := compile(t, src, suiteOptions())
	for _, d := range r.Diagnostics {
		if d.Severity == diag.SeverityError {
			t.Fatalf("%s: %s", d.Code, d.Message)
		}
	}
	generated := string(r.Output.Source)
	for _, want := range []string{
		"sort.Float64Slice(",
		"http.Header(",
		"[]float64(",
		"map[string][]string(",
		"goiface.TakeSortFloats(",
		"goiface.TakeHeader(",
	} {
		if !strings.Contains(generated, want) {
			t.Fatalf("generated Go missing %q:\n%s", want, generated)
		}
	}
	generated += `
func main() {
	fs := emptyFloatSlice(struct{}{})
	if fs == nil || len(fs) != 0 { panic("float slice") }
	fs = append(fs, 3, 1, 2)
	sort.Sort(fs)
	if fs[0] != 1 || fs[2] != 3 { panic(fs) }
	raws := asRawSlice(fs)
	if len(raws) != 3 { panic(len(raws)) }
	h := emptyHeader(struct{}{})
	if h == nil || len(h) != 0 { panic("header") }
	h.Set("x", "y")
	rawh := asRawMap(h)
	if rawh["X"][0] != "y" { panic(rawh) }
	if takeGoSlice(struct{}{}) != 0 { panic("takeGoSlice") }
	if takeGoMap(struct{}{}) != 0 { panic("takeGoMap") }
	m := returnNamedMap(struct{}{})
	if m == nil || len(m) != 0 { panic("returnNamedMap") }
	rfs := returnNamedFloats(struct{}{})
	if rfs == nil || len(rfs) != 0 { panic("returnNamedFloats") }
	if takeImportedFloats(struct{}{}) != 0 { panic("takeImportedFloats") }
	kept := copiedMutation(struct{}{})
	if kept[0] != 2 || kept[1] != 1 { panic("copiedMutation") }
	println("ok")
}
`
	if got := strings.TrimSpace(runCompiled(t, []byte(generated))); got != "ok" {
		t.Fatalf("output = %q", got)
	}
}

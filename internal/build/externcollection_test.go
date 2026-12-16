package build_test

import (
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/diag"
)

// Extern signature views use the same named/raw collection equivalence
// as ordinary value positions. The generated boundary conversion is a
// Go type conversion, not a collection copy: a raw slice passed through
// an extern-declared parameter keeps sharing its backing with the callee.
func TestExternNamedCollectionViewsRun(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: %.2fs on last run, skipping in short mode", 0.4)
	}

	t.Parallel()

	src := `package main

import go "github.com/podhmo/gom/testdata/goiface"

extern go "github.com/podhmo/gom/testdata/goiface" {
  fn MakeRawFloats () -> Float64s
  fn TakeFloat64s (xs: Go.Slice Float) -> Int
  fn MakeRawBearingFloats () -> BearingFloats
  fn TakeBearingFloats (xs: Go.Slice Float) -> Int
  fn MutateFloat64s (xs: Go.Slice Float) -> Unit
}

fn make_floats () -> goiface.Float64s = goiface.MakeRawFloats ()

fn take_floats (xs: Go.Slice Float) -> Int = goiface.TakeFloat64s xs

fn make_bearing () -> goiface.BearingFloats = goiface.MakeRawBearingFloats ()

fn take_bearing (xs: Go.Slice Float) -> Int = goiface.TakeBearingFloats xs

fn mutate_floats (xs: Go.Slice Float) -> Unit = goiface.MutateFloat64s xs
`
	r := compile(t, src, suiteOptions())
	for _, d := range r.Diagnostics {
		if d.Severity == diag.SeverityError {
			t.Fatalf("%s: %s", d.Code, d.Message)
		}
	}
	generated := string(r.Output.Source)
	for _, want := range []string{
		"return goiface.Float64s(tmp",
		"goiface.Float64s(xs)",
		"return goiface.BearingFloats(tmp",
		"goiface.BearingFloats(xs)",
	} {
		if !strings.Contains(generated, want) {
			t.Fatalf("generated Go missing %q:\n%s", want, generated)
		}
	}
	generated += `
func main() {
	if len(makeFloats(struct{}{})) != 0 { panic("makeFloats") }
	xs := []float64{1, 2}
	if takeFloats(xs) != 2 { panic("takeFloats") }
	mutateFloats(xs)
	if xs[0] != 99 { panic(xs) }
	if len(makeBearing(struct{}{})) != 0 { panic("makeBearing") }
	bs := []float64{1, 2, 3}
	if takeBearing(bs) != 3 { panic("takeBearing") }
	println("ok")
}
`
	if got := strings.TrimSpace(runCompiled(t, []byte(generated))); got != "ok" {
		t.Fatalf("output = %q", got)
	}
}

package build_test

import (
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/diag"
)

// TestADTMetadataRuntime exercises the generated registration end to
// end: schema metadata for a user ADT, and concrete Option[shape]
// constructor metadata discovered from a record field.
func TestADTMetadataRuntime(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: skipping generated-program build in short mode")
	}
	t.Parallel()

	src := `package main

type Shape = | Circle (r: Float) | Empty
type Node = { next: Option Shape }

fn make () -> Shape = Circle 1.5
`
	r := compile(t, src, suiteOptions())
	for _, d := range r.Diagnostics {
		if d.Severity == diag.SeverityError {
			t.Fatalf("%s: %s", d.Code, d.Message)
		}
	}
	generated := string(r.Output.Source)
	if !strings.Contains(generated, "RegisterADTConstructors(") || !strings.Contains(generated, "TypeOf[option.Option[shape]]()") {
		t.Fatalf("generated source lacks concrete Option[shape] registration:\n%s", generated)
	}

	check := `package main

import (
	"fmt"
	"os"

	"github.com/podhmo/gom/rt"
	"github.com/podhmo/gom/stdlib/option"
)

func variant(meta rt.ADT, name string) rt.ADTVariant {
	for _, v := range meta.Variants {
		if v.Name == name {
			return v
		}
	}
	panic("missing variant " + name)
}

func main() {
	shapeMeta, ok := rt.LookupADT(rt.TypeOf[shape]())
	if !ok {
		panic("shape metadata missing")
	}
	circle := variant(shapeMeta, "Circle")
	if circle.Construct == nil || len(circle.Fields) != 1 || circle.Fields[0].Name != "r" {
		panic(fmt.Sprintf("bad Circle metadata: %#v", circle))
	}
	if got := circle.Construct(2.5); got != (shape_Circle{R: 2.5}) {
		panic(fmt.Sprintf("bad Circle construction: %#v", got))
	}

	optionMeta, ok := rt.LookupADT(rt.TypeOf[option.Option[shape]]())
	if !ok {
		panic("Option[shape] metadata missing")
	}
	if optionMeta.SchemaOwner != rt.TypeOf[option.Option[any]]() {
		panic(fmt.Sprintf("bad Option schema owner: %v", optionMeta.SchemaOwner))
	}
	some := variant(optionMeta, "Some")
	if some.Construct == nil || len(some.Fields) != 1 || !some.Fields[0].Positional || some.Fields[0].Type != rt.TypeOf[shape]() {
		panic(fmt.Sprintf("bad Some metadata: %#v", some))
	}
	if got := some.Construct(shape_Empty{}); got != (option.Option_Some[shape]{V0: shape_Empty{}}) {
		panic(fmt.Sprintf("bad Some construction: %#v", got))
	}
	none := variant(optionMeta, "None")
	if none.Construct == nil {
		panic("None constructor missing")
	}
	if got := none.Construct(); got != (option.Option_None[shape]{}) {
		panic(fmt.Sprintf("bad None construction: %#v", got))
	}
	fmt.Println("adt-metadata-ok")
	os.Exit(0)
}
`
	gobin, err := lookupGo(t)
	if err != nil {
		t.Skip("no go toolchain on PATH")
	}
	out, err := runCompiledFilesCmd(t, gobin, map[string][]byte{
		"main.go":  r.Output.Source,
		"check.go": []byte(check),
	})
	if err != nil {
		t.Fatalf("generated metadata check failed: %v\noutput: %s", err, out)
	}
	if strings.TrimSpace(out) != "adt-metadata-ok" {
		t.Fatalf("output = %q", out)
	}
}

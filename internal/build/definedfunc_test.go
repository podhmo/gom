package build_test

import (
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/diag"
)

// A raw Go func value is implicitly convertible to a method-less
// defined func type at the value positions Go's assignability rules
// cover. The generated conversion must preserve the named type and
// the closure must still run.
func TestDefinedFuncImplicitConversionRuns(t *testing.T) {
	if testing.Short() {
		t.Skipf("long test: %.2fs on last run, skipping in short mode", 0.4)
	}

	t.Parallel()

	src := `package main

import go "github.com/podhmo/gom/testdata/goiface"

fn make_client (client: Int) -> Result (Ptr goiface.Client) GoError = {
  let opt = goiface.WithHTTPClient client
  goiface.NewClient opt
}

fn annotated (client: Int) -> goiface.ClientOptionsFunc = {
  let opt: goiface.ClientOptionsFunc = goiface.WithHTTPClient client
  opt
}

fn returned (client: Int) -> goiface.ClientOptionsFunc =
  goiface.WithHTTPClient client

fn as_raw (f: goiface.ClientOptionsFunc) -> Go.Func1 (Ptr goiface.Client) = f

fn append_option (fs: Go.Slice goiface.ClientOptionsFunc) (client: Int) -> Go.Slice goiface.ClientOptionsFunc = {
  let opt = goiface.WithHTTPClient client
  Go.Slice.append fs opt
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
		"goiface.ClientOptionsFunc(opt)",
		"func annotated(client int64) goiface.ClientOptionsFunc",
		"return goiface.ClientOptionsFunc(",
		"rt.SliceAppend[goiface.ClientOptionsFunc]",
		"(func(*goiface.Client))(f)",
	} {
		if !strings.Contains(generated, want) {
			t.Fatalf("generated Go missing %q:\n%s", want, generated)
		}
	}
	generated += `
func main() {
	c, err := result.ToGo(makeClient(7))
	if err != nil { panic(err) }
	if c.HTTPClient != 7 { panic(c.HTTPClient) }
	var opt goiface.ClientOptionsFunc = annotated(8)
	opt(c)
	if c.HTTPClient != 8 { panic(c.HTTPClient) }
	var ret goiface.ClientOptionsFunc = returned(9)
	ret(c)
	if c.HTTPClient != 9 { panic(c.HTTPClient) }
	var raw func(*goiface.Client) = asRaw(ret)
	raw(c)
	if c.HTTPClient != 9 { panic(c.HTTPClient) }
	fs := appendOption(nil, 10)
	if len(fs) != 1 { panic(len(fs)) }
	fs[0](c)
	if c.HTTPClient != 10 { panic(c.HTTPClient) }
	println("ok")
}
`
	if got := strings.TrimSpace(runCompiled(t, []byte(generated))); got != "ok" {
		t.Fatalf("output = %q", got)
	}
}

package iface

import (
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/types"
)

func TestSurfaceDifferences(t *testing.T) {
	member := func() *Member {
		return &Member{Kind: MemberFn, Name: "work", Type: types.Fn(types.Int, types.FuncParam{Type: types.Int}), Arity: 1, MethodName: "Work"}
	}
	abstract := &Member{Kind: MemberType, Name: "Worker", Body: &check.AbstractType{}}
	record := &Member{Kind: MemberType, Name: "Worker", Body: &check.RecordType{}}

	base := &Package{Name: "lib", Members: map[string]*Member{
		"work":   member(),
		"Worker": abstract,
	}}
	if diffs := SurfaceDifferences(base, base); len(diffs) != 0 {
		t.Fatalf("same surface differs: %#v", diffs)
	}

	tests := []struct {
		name   string
		mutate func(*Package)
		reason string
	}{
		{"missing member", func(p *Package) { delete(p.Members, "work") }, "missing_member"},
		{"added member", func(p *Package) { p.Members["extra"] = &Member{Kind: MemberLet, Name: "extra", Type: types.Int} }, "added_member"},
		{"signature", func(p *Package) {
			p.Members["work"].Type = types.Fn(types.Int, types.FuncParam{Type: types.String})
		}, "signature_changed"},
		{"method contract", func(p *Package) { p.Members["work"].MethodName = "" }, "method_contract_changed"},
		{"abstraction", func(p *Package) { p.Members["Worker"] = record }, "abstraction_changed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			after := &Package{Name: "lib", Members: map[string]*Member{
				"work":   member(),
				"Worker": abstract,
			}}
			tc.mutate(after)
			diffs := SurfaceDifferences(base, after)
			if len(diffs) == 0 {
				t.Fatal("difference missing")
			}
			found := false
			for _, d := range diffs {
				if d.Reason == tc.reason {
					found = true
				}
			}
			if !found {
				t.Fatalf("reason %s missing in %#v", tc.reason, diffs)
			}
		})
	}
}

func TestMetadataDifferences(t *testing.T) {
	before := []byte(`package lib

fn pure (x: Int) -> Int

fn call (f: Unit -> Unit) -> Unit
`)
	after := []byte(`package lib

//gom:result-notaint pure 0
fn pure (x: Int) -> Int

//gom:noescape call 0
fn call (f: Unit -> Unit) -> Unit

//gom:role-method serve
@method
fn (h: Handler) serve () -> Unit
`)
	diffs := MetadataDifferences(before, after)
	want := map[string]string{
		"pure":  "result_notaint_contract_changed",
		"call":  "noescape_contract_changed",
		"serve": "method_contract_visibility_changed",
	}
	if len(diffs) != len(want) {
		t.Fatalf("metadata differences = %#v", diffs)
	}
	for _, d := range diffs {
		if want[d.Member] != d.Reason {
			t.Fatalf("unexpected metadata difference: %#v", d)
		}
	}
	if diffs := MetadataDifferences(after, after); len(diffs) != 0 {
		t.Fatalf("same metadata differs: %#v", diffs)
	}
	noted := []byte(strings.Replace(string(after), "//gom:role-method serve\n", "//gom:role-method serve as fmt.Stringer or a similar role\n", 1))
	if diffs := MetadataDifferences(after, noted); len(diffs) != 0 {
		t.Fatalf("role-method note changed metadata: %#v", diffs)
	}
}

package iface

import (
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

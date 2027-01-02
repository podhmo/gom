package surface

import (
	"strings"
	"testing"
)

func diffTestInventory(rows ...Row) *Inventory {
	return &Inventory{
		Schema:  SchemaV1,
		Package: PackageInfo{Name: "pkg", Files: []string{"a.gom"}},
		Rows:    rows,
	}
}

func exportedBool(v bool) *bool { return &v }

func TestDiffInventoriesSameIgnoresFileMovement(t *testing.T) {
	base := diffTestInventory(Row{
		Kind: "member", Gom: "f", File: "a.gom", Visibility: "positive", MemberKind: "function",
		Go: &GoFacets{Name: "F", Exported: exportedBool(true)}, Logical: &LogicalSurface{Type: "Int -> Int"},
	})
	current := diffTestInventory(Row{
		Kind: "member", Gom: "f", File: "b.gom", Visibility: "positive", MemberKind: "function",
		Go: &GoFacets{Name: "F", Exported: exportedBool(true)}, Logical: &LogicalSurface{Type: "Int -> Int"},
	})
	diff, err := DiffInventories(base, current, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if diff.Status != "same" || len(diff.Changes) != 0 || diff.Summary.Unchanged != 1 {
		t.Fatalf("diff = %#v", diff)
	}
}

func TestDiffInventoriesReportsAddedRemovedAndChangedFields(t *testing.T) {
	base := diffTestInventory(
		Row{Kind: "type", Gom: "Old", Visibility: "public-transparent", Representation: "record", Go: simpleGo("Old")},
		Row{Kind: "member", Gom: "fold", Visibility: "positive", MemberKind: "function", Go: simpleGo("Fold"), Logical: &LogicalSurface{Type: "b -> a -> b"}},
	)
	current := diffTestInventory(
		Row{Kind: "type", Gom: "New", Visibility: "public-transparent", Representation: "record", Go: simpleGo("New")},
		Row{Kind: "member", Gom: "fold", Visibility: "hidden", MemberKind: "function", Go: simpleGo("Fold"), Logical: &LogicalSurface{Type: "b -> ~acc: a -> b"}},
	)
	diff, err := DiffInventories(base, current, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if diff.Status != "changed" || diff.Summary.Added != 1 || diff.Summary.Removed != 1 || diff.Summary.Changed != 1 {
		t.Fatalf("summary = %#v changes=%#v", diff.Summary, diff.Changes)
	}
	var changed *Change
	for i := range diff.Changes {
		if diff.Changes[i].Kind == "changed" {
			changed = &diff.Changes[i]
		}
	}
	if changed == nil {
		t.Fatalf("missing changed row: %#v", diff.Changes)
	}
	fields := map[string]FieldChange{}
	for _, f := range changed.Fields {
		fields[f.Field] = f
	}
	if fields["visibility"].Base != "positive" || fields["visibility"].Current != "hidden" {
		t.Fatalf("visibility change = %#v (all %#v)", fields["visibility"], changed.Fields)
	}
	if fields["logical.type"].Base != "b -> a -> b" || fields["logical.type"].Current != "b -> ~acc: a -> b" {
		t.Fatalf("logical change = %#v (all %#v)", fields["logical.type"], changed.Fields)
	}
}

func TestDiffInventoriesFiltersPartialRowsByDefault(t *testing.T) {
	base := diffTestInventory()
	current := diffTestInventory(
		Row{Kind: "generated_internal", Gom: "T", Role: "display-helper", Go: simpleGo("gomShowT")},
		Row{Kind: "member", MemberKind: "function", Origin: "handwritten", Go: simpleGo("Shim")},
	)
	diff, err := DiffInventories(base, current, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(diff.Changes) != 0 {
		t.Fatalf("default diff included partial rows: %#v", diff.Changes)
	}
	diff, err = DiffInventories(base, current, DiffOptions{IncludeInternal: true, IncludeHandwritten: true})
	if err != nil {
		t.Fatal(err)
	}
	if diff.Summary.Added != 2 {
		t.Fatalf("opt-in diff added = %d, want 2: %#v", diff.Summary.Added, diff.Changes)
	}
}

func TestDiffInventoriesKeysHandwrittenMethodsByOwner(t *testing.T) {
	methodRow := func(owner, signature string) Row {
		return Row{
			Kind:       "member",
			MemberKind: "method",
			Origin:     "handwritten",
			Owner:      &TypeRef{Go: owner, Exported: true},
			Go:         &GoFacets{Method: &GoMethod{Name: "M", Exported: true, Receiver: owner}},
			Logical:    &LogicalSurface{Type: signature},
		}
	}
	base := diffTestInventory(methodRow("A", "func() string"), methodRow("B", "func() string"))
	current := diffTestInventory(methodRow("A", "func(x int) string"), methodRow("B", "func() string"))
	diff, err := DiffInventories(base, current, DiffOptions{IncludeHandwritten: true})
	if err != nil {
		t.Fatal(err)
	}
	if diff.Summary.Changed != 1 || len(diff.Changes) != 1 {
		t.Fatalf("diff summary = %#v changes=%#v", diff.Summary, diff.Changes)
	}
	change := diff.Changes[0]
	if change.Key != "member:method:go:A.M" {
		t.Fatalf("changed key = %q, want member:method:go:A.M", change.Key)
	}
	if len(change.Fields) == 0 || change.Fields[0].Field != "logical.type" {
		t.Fatalf("changed fields = %#v", change.Fields)
	}
}

func TestDiffInventoriesRejectsPackageMismatch(t *testing.T) {
	base := diffTestInventory()
	current := diffTestInventory()
	current.Package.Name = "other"
	_, err := DiffInventories(base, current, DiffOptions{})
	if err == nil || !strings.Contains(err.Error(), "compares one package") {
		t.Fatalf("err = %v", err)
	}
}

func TestDiffInventoriesRejectsDuplicateKeys(t *testing.T) {
	row := Row{Kind: "member", Gom: "f", MemberKind: "function"}
	base := diffTestInventory(row, row)
	_, err := DiffInventories(base, diffTestInventory(), DiffOptions{})
	if err == nil || !strings.Contains(err.Error(), "duplicate diff key") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadInventoryRejectsOtherSchema(t *testing.T) {
	_, err := LoadInventory([]byte(`{"schema":"gom.surface.v2","package":{"name":"p","files":[]},"rows":[]}`))
	if err == nil || !strings.Contains(err.Error(), "gom.surface.v1") {
		t.Fatalf("err = %v", err)
	}
}

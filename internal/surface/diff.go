package surface

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
)

// DiffSchemaV1 is the deterministic JSON schema of `gom surface diff`.
const DiffSchemaV1 = "gom.surface.diff.v1"

// DiffOptions selects the partial row families included in a diff.
// generated_internal rows are implementation detail by contract, and
// handwritten rows are a partial package-directory scan, so both are
// opt-in rather than part of the default compatibility gate.
type DiffOptions struct {
	IncludeInternal    bool
	IncludeHandwritten bool
}

// Diff is the machine-readable result of comparing two inventories.
// A change is a syntactic surface difference, not a semantic verdict
// about API compatibility.
type Diff struct {
	Schema  string       `json:"schema"`
	Status  string       `json:"status"`
	Base    DiffEndpoint `json:"base"`
	Current DiffEndpoint `json:"current"`
	Summary DiffSummary  `json:"summary"`
	Changes []Change     `json:"changes"`
}

// DiffEndpoint identifies one compared inventory.
type DiffEndpoint struct {
	Schema  string `json:"schema"`
	Package string `json:"package"`
}

// DiffSummary counts rows by diff outcome after filtering.
type DiffSummary struct {
	Added     int `json:"added"`
	Removed   int `json:"removed"`
	Changed   int `json:"changed"`
	Unchanged int `json:"unchanged"`
}

// Change is one added, removed, or changed inventory row.
type Change struct {
	Kind    string        `json:"kind"`
	Key     string        `json:"key"`
	RowKind string        `json:"row_kind"`
	Base    *Row          `json:"base,omitempty"`
	Current *Row          `json:"current,omitempty"`
	Fields  []FieldChange `json:"fields,omitempty"`
}

// FieldChange is one differing JSON field inside a changed row. The
// file field is intentionally ignored: moving a declaration between
// direct package files is not a surface change.
type FieldChange struct {
	Field   string `json:"field"`
	Base    any    `json:"base"`
	Current any    `json:"current"`
}

// LoadInventory parses one gom.surface.v1 JSON document. Unknown
// additive fields are ignored so newer v1 inventories remain readable;
// a different schema version is rejected explicitly.
func LoadInventory(data []byte) (*Inventory, error) {
	var inv Inventory
	if err := json.Unmarshal(data, &inv); err != nil {
		return nil, err
	}
	if inv.Schema != SchemaV1 {
		return nil, fmt.Errorf("schema %q, want %q", inv.Schema, SchemaV1)
	}
	return &inv, nil
}

// DiffInventories compares two inventories for the same logical Gom
// package. Rows are matched by semantic owner/name rather than file,
// so moving a declaration between direct package files is not a diff.
func DiffInventories(base, current *Inventory, opts DiffOptions) (*Diff, error) {
	if base == nil || current == nil {
		return nil, fmt.Errorf("surface diff: nil inventory")
	}
	if base.Schema != SchemaV1 {
		return nil, fmt.Errorf("base schema %q, want %q", base.Schema, SchemaV1)
	}
	if current.Schema != SchemaV1 {
		return nil, fmt.Errorf("current schema %q, want %q", current.Schema, SchemaV1)
	}
	if base.Package.Name != current.Package.Name {
		return nil, fmt.Errorf("surface diff compares one package: base is %q, current is %q", base.Package.Name, current.Package.Name)
	}

	baseRows, err := indexDiffRows(base.Rows, opts)
	if err != nil {
		return nil, fmt.Errorf("base inventory: %w", err)
	}
	currentRows, err := indexDiffRows(current.Rows, opts)
	if err != nil {
		return nil, fmt.Errorf("current inventory: %w", err)
	}
	keys := map[string]bool{}
	for key := range baseRows {
		keys[key] = true
	}
	for key := range currentRows {
		keys[key] = true
	}
	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)

	out := &Diff{
		Schema:  DiffSchemaV1,
		Status:  "same",
		Base:    DiffEndpoint{Schema: base.Schema, Package: base.Package.Name},
		Current: DiffEndpoint{Schema: current.Schema, Package: current.Package.Name},
		Changes: []Change{},
	}
	for _, key := range ordered {
		b, hasBase := baseRows[key]
		c, hasCurrent := currentRows[key]
		switch {
		case !hasBase:
			row := c
			out.Changes = append(out.Changes, Change{Kind: "added", Key: key, RowKind: row.Kind, Current: &row})
			out.Summary.Added++
		case !hasCurrent:
			row := b
			out.Changes = append(out.Changes, Change{Kind: "removed", Key: key, RowKind: row.Kind, Base: &row})
			out.Summary.Removed++
		default:
			fields := changedFields(b, c)
			if len(fields) == 0 {
				out.Summary.Unchanged++
				continue
			}
			brow, crow := b, c
			out.Changes = append(out.Changes, Change{Kind: "changed", Key: key, RowKind: c.Kind, Base: &brow, Current: &crow, Fields: fields})
			out.Summary.Changed++
		}
	}
	if len(out.Changes) != 0 {
		out.Status = "changed"
	}
	return out, nil
}

func indexDiffRows(rows []Row, opts DiffOptions) (map[string]Row, error) {
	out := map[string]Row{}
	for _, row := range rows {
		if row.Kind == "generated_internal" && !opts.IncludeInternal {
			continue
		}
		if row.Origin == "handwritten" && !opts.IncludeHandwritten {
			continue
		}
		key := diffKey(row)
		if key == "" {
			return nil, fmt.Errorf("cannot derive diff key for row kind %q gom %q", row.Kind, row.Gom)
		}
		if _, ok := out[key]; ok {
			return nil, fmt.Errorf("duplicate diff key %q", key)
		}
		out[key] = row
	}
	return out, nil
}

func diffKey(row Row) string {
	owner := ""
	if row.Owner != nil {
		owner = row.Owner.Gom
	}
	variant := ""
	if row.Variant != nil {
		variant = row.Variant.Gom
	}
	goName := ""
	if row.Go != nil {
		goName = goSortKey(row.Go)
	}
	switch row.Kind {
	case "type":
		return "type:" + row.Gom
	case "variant":
		return "variant:" + row.Gom
	case "record_field":
		return "record_field:" + owner + "." + row.Gom
	case "variant_payload":
		return "variant_payload:" + owner + "." + variant + "." + row.Gom
	case "member":
		if row.Gom != "" {
			return "member:" + row.MemberKind + ":" + row.Gom
		}
		if row.MemberKind == "method" {
			ownerGo := ""
			if row.Owner != nil {
				ownerGo = row.Owner.Go
				if ownerGo == "" {
					ownerGo = row.Owner.Gom
				}
			}
			return "member:method:go:" + ownerGo + "." + goName
		}
		return "member:" + row.MemberKind + ":go:" + goName
	case "method_impl":
		return "method_impl:" + row.Gom
	case "generated_internal":
		return "generated_internal:" + row.Role + ":" + row.Gom + ":" + goName
	default:
		return ""
	}
}

func changedFields(base, current Row) []FieldChange {
	bm := canonicalRowMap(base)
	cm := canonicalRowMap(current)
	delete(bm, "file")
	delete(cm, "file")
	bflat := flattenRowMap(bm)
	cflat := flattenRowMap(cm)
	keys := map[string]bool{}
	for key := range bflat {
		keys[key] = true
	}
	for key := range cflat {
		keys[key] = true
	}
	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)
	var out []FieldChange
	for _, key := range ordered {
		bv, bok := bflat[key]
		cv, cok := cflat[key]
		if bok && cok && reflect.DeepEqual(bv, cv) {
			continue
		}
		out = append(out, FieldChange{Field: key, Base: bv, Current: cv})
	}
	return out
}

func canonicalRowMap(row Row) map[string]any {
	data, err := json.Marshal(row)
	if err != nil {
		panic(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		panic(err)
	}
	return out
}

func flattenRowMap(in map[string]any) map[string]any {
	out := map[string]any{}
	var walk func(prefix string, m map[string]any)
	walk = func(prefix string, m map[string]any) {
		keys := make([]string, 0, len(m))
		for key := range m {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			path := key
			if prefix != "" {
				path = prefix + "." + key
			}
			if child, ok := m[key].(map[string]any); ok {
				if len(child) == 0 {
					out[path] = child
				} else {
					walk(path, child)
				}
				continue
			}
			out[path] = m[key]
		}
	}
	walk("", in)
	return out
}

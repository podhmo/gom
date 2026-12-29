package iface

import (
	"maps"
	"slices"

	"github.com/podhmo/gom/internal/check"
)

// SurfaceDifference is one semantic public-API difference between two
// compiled interfaces. Reason is stable machine-readable data; Member is
// empty only for package-level differences.
type SurfaceDifference struct {
	Member string
	Reason string
}

// MetadataDifferences compares the importer-visible escape and taint
// contracts carried as .gomi directives. These directives are comments,
// so they do not appear in the typed Member surface, but they still
// change how importers judge Scope escape and result taint.
func MetadataDifferences(before, after []byte) []SurfaceDifference {
	var out []SurfaceDifference
	out = append(out, indexDirectiveDifferences("noescape_contract_changed", ScanNoescape(before), ScanNoescape(after))...)
	out = append(out, indexDirectiveDifferences("result_notaint_contract_changed", ScanNotaint(before), ScanNotaint(after))...)
	out = append(out, nameDirectiveDifferences("method_oracle_contract_changed", ScanOracleOnly(before), ScanOracleOnly(after))...)
	return out
}

func nameDirectiveDifferences(reason string, before, after []string) []SurfaceDifference {
	beforeSet := map[string]bool{}
	for _, name := range before {
		beforeSet[name] = true
	}
	afterSet := map[string]bool{}
	for _, name := range after {
		afterSet[name] = true
	}
	names := map[string]bool{}
	for name := range beforeSet {
		names[name] = true
	}
	for name := range afterSet {
		names[name] = true
	}
	var out []SurfaceDifference
	for _, name := range slices.Sorted(maps.Keys(names)) {
		if beforeSet[name] != afterSet[name] {
			out = append(out, SurfaceDifference{Member: name, Reason: reason})
		}
	}
	return out
}

func indexDirectiveDifferences(reason string, before, after map[string][]int) []SurfaceDifference {
	names := map[string]bool{}
	for name := range before {
		names[name] = true
	}
	for name := range after {
		names[name] = true
	}
	var out []SurfaceDifference
	for _, name := range slices.Sorted(maps.Keys(names)) {
		if !slices.Equal(before[name], after[name]) {
			out = append(out, SurfaceDifference{Member: name, Reason: reason})
		}
	}
	return out
}

// SurfaceDifferences compares the semantic public surface of two
// compiled interfaces. It is intentionally stricter than conformance:
// migration verification must preserve the member set, fn/let kind,
// signature, arity, method contract, type parameter shape, and type
// abstraction/body rather than merely accept a compatible implementation.

func SurfaceDifferences(before, after *Package) []SurfaceDifference {
	if before == nil || after == nil {
		return []SurfaceDifference{{Reason: "missing_surface"}}
	}
	var out []SurfaceDifference
	if before.Name != after.Name {
		out = append(out, SurfaceDifference{Reason: "package_changed"})
	}
	for _, name := range slices.Sorted(maps.Keys(before.Members)) {
		b := before.Members[name]
		a := after.Members[name]
		if a == nil {
			out = append(out, SurfaceDifference{Member: name, Reason: "missing_member"})
			continue
		}
		out = append(out, memberDifferences(b, a)...)
	}
	for _, name := range slices.Sorted(maps.Keys(after.Members)) {
		if before.Members[name] == nil {
			out = append(out, SurfaceDifference{Member: name, Reason: "added_member"})
		}
	}
	return out
}

func memberDifferences(before, after *Member) []SurfaceDifference {
	var out []SurfaceDifference
	add := func(reason string) {
		out = append(out, SurfaceDifference{Member: before.Name, Reason: reason})
	}
	if before.Kind != after.Kind {
		add("kind_changed")
		return out
	}
	if before.Arity != after.Arity {
		add("arity_changed")
	}
	if (before.Type == nil) != (after.Type == nil) {
		add("signature_changed")
	} else if before.Type != nil && !alphaEqual(before.Type, after.Type) {
		add("signature_changed")
	}
	if before.MethodName != after.MethodName {
		add("method_contract_changed")
	}
	if before.Kind == MemberType {
		if before.TParams != after.TParams {
			add("type_shape_changed")
		} else {
			_, beforeAbstract := before.Body.(*check.AbstractType)
			_, afterAbstract := after.Body.(*check.AbstractType)
			if beforeAbstract != afterAbstract {
				add("abstraction_changed")
			} else if !typeBodiesEqual(before.Body, after.Body) {
				add("type_shape_changed")
			}
		}
	}
	return out
}

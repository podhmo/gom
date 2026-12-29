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

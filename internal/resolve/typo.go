package resolve

import (
	"fmt"
	"sort"
	"strings"

	"github.com/podhmo/gom/internal/diag"
)

type memberTypoCandidate struct {
	name     string
	distance int
}

type memberUse int

const (
	memberUseValue memberUse = iota + 1
	memberUseType
	memberUseConstructor
)

// memberTypoCandidates returns the nearest member names in table for
// name. The first implementation deliberately keeps the threshold at
// optimal-string-alignment distance 1: enough for one-letter typos and
// transpositions, too narrow for the noisy distance-2 lookalikes.
func memberTypoCandidates(table map[string]*Symbol, name string) []memberTypoCandidate {
	return memberTypoCandidatesForUse(table, name, memberUseValue, false)
}

func memberTypoCandidatesForUse(table map[string]*Symbol, name string, use memberUse, namespaceHop bool) []memberTypoCandidate {
	return capMemberTypoCandidates(memberTypoCandidatesForUseAll(table, name, use, namespaceHop))
}

func memberTypoCandidatesForUseAll(table map[string]*Symbol, name string, use memberUse, namespaceHop bool) []memberTypoCandidate {
	var out []memberTypoCandidate
	for member, sym := range table {
		if sym == nil {
			continue
		}
		if sym.Hidden != "" {
			continue // correcting to this member would only move the user to E0501
		}
		if !memberCandidateKind(sym.Kind, use, namespaceHop) {
			continue
		}
		if d := osaDistance(name, member); d == 1 {
			out = append(out, memberTypoCandidate{name: member, distance: d})
		}
	}
	sortMemberTypoCandidates(out)
	return out
}

func sortMemberTypoCandidates(out []memberTypoCandidate) {
	sort.Slice(out, func(i, j int) bool {
		if out[i].distance != out[j].distance {
			return out[i].distance < out[j].distance
		}
		return out[i].name < out[j].name
	})
}

func capMemberTypoCandidates(out []memberTypoCandidate) []memberTypoCandidate {
	if len(out) > 3 {
		return out[:3]
	}
	return out
}

func memberCandidateKind(k Kind, use memberUse, namespaceHop bool) bool {
	switch use {
	case memberUseValue:
		return valueCandidateKind(k) || (namespaceHop && k == KindType)
	case memberUseType:
		return k == KindType
	case memberUseConstructor:
		return k == KindCtor
	default:
		panic("unreachable")
	}
}

// valueTypoCandidates returns nearby value-level names visible through
// the lexical scope chain. Names are deduplicated before filtering so an
// inner binding — even one unusable in this position — shadows an outer
// binding of the same spelling.
func valueTypoCandidates(sc *scope, name string, inTest bool) []memberTypoCandidate {
	if len([]rune(name)) < 3 {
		return nil
	}
	seen := map[string]bool{}
	ref := sc
	var out []memberTypoCandidate
	for ; sc != nil; sc = sc.parent {
		for member, sym := range sc.terms {
			if seen[member] {
				continue
			}
			seen[member] = true
			if sym == nil || !valueCandidateKind(sym.Kind) {
				continue
			}
			if sym.Hidden != "" || (sym.TestOnly && !inTest) || (sym.Kind == KindBuiltin && testOnlyBuiltinName(member)) {
				continue
			}
			if !constructorOwnerVisible(ref, sym) {
				continue
			}
			if d := osaDistance(name, member); d == 1 {
				out = append(out, memberTypoCandidate{name: member, distance: d})
			}
		}
	}
	sortMemberTypoCandidates(out)
	return capMemberTypoCandidates(out)
}

// constructorOwnerVisible reports whether a constructor typo candidate's
// owning type still resolves to the same type symbol at the reference
// position. Metadata-less constructors stay unfiltered: older test
// doubles and external symbols predate the owner link.
func constructorOwnerVisible(sc *scope, sym *Symbol) bool {
	if sym.Kind != KindCtor || sym.Owner == nil {
		return true
	}
	return sc.lookupType(sym.Owner.Name) == sym.Owner
}

// combinedMemberCtorTypoCandidates merges module-member candidates
// with constructor candidates from the same-named owning type. A
// module member of the same spelling shadows the constructor even
// when that member is the wrong kind: correcting the typo would
// resolve to the member, not to the constructor fallback.
func combinedMemberCtorTypoCandidates(members, ctors map[string]*Symbol, name string, use memberUse, namespaceHop bool) []memberTypoCandidate {
	out := memberTypoCandidatesForUse(members, name, use, namespaceHop)
	seen := make(map[string]bool, len(out))
	for _, c := range out {
		seen[c.name] = true
	}
	for _, c := range memberTypoCandidatesForUseAll(ctors, name, memberUseConstructor, false) {
		if _, shadowed := members[c.name]; shadowed {
			continue
		}
		if seen[c.name] {
			continue
		}
		seen[c.name] = true
		out = append(out, c)
	}
	sortMemberTypoCandidates(out)
	return capMemberTypoCandidates(out)
}

type importableModuleCandidate struct {
	name     string
	path     string
	distance int
}

// importableModuleCandidates returns exact and one-edit matches in
// the driver-injected importable-module index. Exact matches sort
// before typo matches because distance is the primary key.
func importableModuleCandidates(index map[string]string, name string) []importableModuleCandidate {
	var out []importableModuleCandidate
	for short, path := range index {
		if d := osaDistance(name, short); d <= 1 {
			out = append(out, importableModuleCandidate{name: short, path: path, distance: d})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].distance != out[j].distance {
			return out[i].distance < out[j].distance
		}
		return out[i].name < out[j].name
	})
	if len(out) > 0 && out[0].distance == 0 {
		return out[:1]
	}
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}

func addImportableModuleCandidates(d diag.Diagnostic, index map[string]string, name string, lookup func(string) *Symbol, imported func(importableModuleCandidate) bool, addFix func(diag.Diagnostic, importableModuleCandidate) diag.Diagnostic) diag.Diagnostic {
	all := importableModuleCandidates(index, name)
	candidates := make([]importableModuleCandidate, 0, len(all))
	for _, c := range all {
		if sym := lookup(c.name); sym != nil {
			if sym.Kind != KindModule || (sym.Package != c.name && sym.Package != c.path) {
				continue
			}
		}
		candidates = append(candidates, c)
	}
	if len(candidates) == 0 {
		return d
	}
	data := make([]map[string]any, len(candidates))
	quoted := make([]string, len(candidates))
	for i, c := range candidates {
		match := "typo"
		if c.distance == 0 {
			match = "exact"
		}
		data[i] = map[string]any{"name": c.name, "path": c.path, "edit_distance": c.distance, "match": match}
		quoted[i] = "`" + c.name + "`"
	}
	d = d.Set("candidates", data)
	if len(quoted) > 1 || candidates[0].distance != 0 {
		if len(quoted) == 1 {
			d = d.AddNote(fmt.Sprintf("did you mean %s?", quoted[0]))
		} else {
			d = d.AddNote(fmt.Sprintf("did you mean one of %s, or %s?",
				strings.Join(quoted[:len(quoted)-1], ", "), quoted[len(quoted)-1]))
		}
	}
	first := candidates[0]
	if lookup(first.name) == nil && (imported == nil || !imported(first)) {
		d = d.AddNote(fmt.Sprintf("add import %q to use the standard library package (%s)", first.name, first.path))
		if addFix != nil {
			d = addFix(d, first)
		}
	}
	return d
}

func valueCandidateKind(k Kind) bool {
	switch k {
	case KindVar, KindFunc, KindCtor, KindBuiltin:
		return true
	case KindType, KindField, KindModule, KindTypeVar, KindMethod:
		return false
	default:
		panic("unreachable")
	}
}

func testOnlyBuiltinName(name string) bool {
	switch name {
	case "assert", "assert_eq", "snapshot":
		return true
	default:
		return false
	}
}

func addValueTypoCandidates(d diag.Diagnostic, sc *scope, name string, inTest bool) diag.Diagnostic {
	return addTypoCandidates(d, valueTypoCandidates(sc, name, inTest))
}

func addMemberTypoCandidates(d diag.Diagnostic, table map[string]*Symbol, name string, use memberUse, namespaceHop bool) diag.Diagnostic {
	return addTypoCandidates(d, memberTypoCandidatesForUse(table, name, use, namespaceHop))
}

func addCombinedMemberCtorTypoCandidates(d diag.Diagnostic, members, ctors map[string]*Symbol, name string, use memberUse, namespaceHop bool) diag.Diagnostic {
	return addTypoCandidates(d, combinedMemberCtorTypoCandidates(members, ctors, name, use, namespaceHop))
}

func addTypoCandidates(d diag.Diagnostic, candidates []memberTypoCandidate) diag.Diagnostic {
	if len(candidates) == 0 {
		return d
	}
	data := make([]map[string]any, len(candidates))
	quoted := make([]string, len(candidates))
	for i, c := range candidates {
		data[i] = map[string]any{"name": c.name, "edit_distance": c.distance}
		quoted[i] = "`" + c.name + "`"
	}
	d = d.Set("candidates", data)
	if len(quoted) == 1 {
		return d.AddNote(fmt.Sprintf("did you mean %s?", quoted[0]))
	}
	return d.AddNote(fmt.Sprintf("did you mean one of %s, or %s?",
		strings.Join(quoted[:len(quoted)-1], ", "), quoted[len(quoted)-1]))
}

// osaDistance is the optimal string alignment edit distance: insertion,
// deletion, substitution, and adjacent transposition each cost one. It
// operates on runes because member names are user-facing identifiers.
func osaDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prevprev := make([]int, len(rb)+1)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			cur[j] = min3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				cur[j] = min(cur[j], prevprev[j-2]+1)
			}
		}
		copy(prevprev, prev)
		copy(prev, cur)
	}
	return prev[len(rb)]
}

func min3(a, b, c int) int {
	return min(min(a, b), c)
}

package iface

import (
	"strings"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/syntax"
)

// priorDeclText is the surface text of one public declaration in a
// prior interface. Regeneration may reuse it when the typed surface it
// denotes is unchanged; unlike alias provenance in the compiler core,
// this is only a documentation-spelling carry inside gom info.
type priorDeclText struct {
	text         string
	carryAliases map[string]bool // same-package arity-0 transparent aliases used by the declaration
}

// priorPublicDeclTexts indexes reusable declaration text by member
// name. Attribute-carrying fn declarations are excluded because their
// syntax span starts after the attribute; carrying the span alone would
// silently drop the attribute. Multi-binding lets are excluded because
// regeneration renders one interface member per bound name.
func priorPublicDeclTexts(src []byte) map[string]priorDeclText {
	if len(src) == 0 {
		return nil
	}
	f, _ := syntax.ParseInterface(src, "<prior>.gomi")
	if f == nil {
		return nil
	}
	aliases := priorTransparentAliases(f)
	out := map[string]priorDeclText{}
	for _, decl := range f.Decls {
		carryAliases := map[string]bool{}
		for name := range aliases {
			if declUsesTransparentAlias(decl, map[string]bool{name: true}) {
				carryAliases[name] = true
			}
		}
		switch d := decl.(type) {
		case *syntax.FnDecl:
			if d.Name == nil || d.Method || d.Extern || d.AttrSp.End != 0 {
				continue
			}
			if text := declText(src, d.Sp.Start, d.Sp.End); text != "" {
				out[d.Name.Name] = priorDeclText{text: text, carryAliases: carryAliases}
			}
		case *syntax.LetDecl:
			names := map[string]bool{}
			bindNames(d.Pat, names)
			if len(names) != 1 {
				continue
			}
			for name := range names {
				if text := declText(src, d.Sp.Start, d.Sp.End); text != "" {
					out[name] = priorDeclText{text: text, carryAliases: carryAliases}
				}
			}
		case *syntax.TypeDecl:
			if d.Name == nil {
				continue
			}
			if text := declText(src, d.Sp.Start, d.Sp.End); text != "" {
				out[d.Name.Name] = priorDeclText{text: text, carryAliases: carryAliases}
			}
		case *syntax.ImportDecl, *syntax.TestDecl, *syntax.ExternDecl:
		default:
			panic("unreachable")
		}
	}
	return out
}

// priorTransparentAliases returns the same-package arity-0 transparent
// aliases declared publicly by the prior interface. Those are the only
// spellings wave86 lane A attempts to carry; parameterized aliases and
// imported aliases remain outside the prototype.
func priorTransparentAliases(f *syntax.File) map[string]bool {
	out := map[string]bool{}
	for _, decl := range f.Decls {
		d, ok := decl.(*syntax.TypeDecl)
		if !ok || d.Name == nil || len(d.Params) != 0 {
			continue
		}
		if _, ok := d.Body.(*syntax.AliasBody); ok {
			out[d.Name.Name] = true
		}
	}
	return out
}

func declUsesTransparentAlias(decl syntax.Decl, aliases map[string]bool) bool {
	if len(aliases) == 0 {
		return false
	}
	typeUses := func(t syntax.TypeExpr) bool { return typeExprUsesTransparentAlias(t, aliases) }
	switch d := decl.(type) {
	case *syntax.FnDecl:
		for _, p := range d.Params {
			if typeUses(p.Type) {
				return true
			}
		}
		return typeUses(d.Ret)
	case *syntax.LetDecl:
		return typeUses(d.Type)
	case *syntax.TypeDecl:
		switch b := d.Body.(type) {
		case *syntax.SumBody:
			for _, v := range b.Variants {
				for _, f := range v.Params {
					if typeUses(f.Type) {
						return true
					}
				}
			}
		case *syntax.RecordBody:
			for _, f := range b.Fields {
				if typeUses(f.Type) {
					return true
				}
			}
		case *syntax.AliasBody:
			return typeUses(b.Type)
		case *syntax.AbstractBody:
		default:
			panic("unreachable")
		}
	case *syntax.ImportDecl, *syntax.TestDecl, *syntax.ExternDecl:
	default:
		panic("unreachable")
	}
	return false
}

func typeExprUsesTransparentAlias(t syntax.TypeExpr, aliases map[string]bool) bool {
	switch t := t.(type) {
	case nil:
		return false
	case *syntax.TypeVar:
		return false
	case *syntax.TypeName:
		return t.Qual == nil && t.Name != nil && aliases[t.Name.Name]
	case *syntax.TypeApp:
		if typeExprUsesTransparentAlias(t.Ctor, aliases) {
			return true
		}
		for _, a := range t.Args {
			if typeExprUsesTransparentAlias(a, aliases) {
				return true
			}
		}
	case *syntax.TypeFn:
		for _, p := range t.Params {
			if typeExprUsesTransparentAlias(p.Type, aliases) {
				return true
			}
		}
		return typeExprUsesTransparentAlias(t.Ret, aliases)
	case *syntax.TypeTuple:
		for _, e := range t.Elems {
			if typeExprUsesTransparentAlias(e, aliases) {
				return true
			}
		}
	case *syntax.TypeRecord:
		for _, f := range t.Fields {
			if typeExprUsesTransparentAlias(f.Type, aliases) {
				return true
			}
		}
	default:
		panic("unreachable")
	}
	return false
}

func declText(src []byte, start, end int) string {
	if start < 0 || end > len(src) || start >= end {
		return ""
	}
	return strings.TrimSpace(string(src[start:end]))
}

// priorSpellingMatches reports whether the prior public member and the
// implementation member denote the same interface contract. This is the
// existing conformance equality, with two deliberate tightenings for
// regeneration: arity narrowing is not carried, and abstract type bodies
// are left to the explicit abstract-claim mechanism.
func priorSpellingMatches(prior, impl *Member) bool {
	if prior == nil || impl == nil {
		return false
	}
	switch prior.Kind {
	case MemberFn:
		if impl.Kind != MemberFn && impl.Kind != MemberLet {
			return false
		}
		arity := impl.Arity
		if impl.Kind == MemberLet {
			arity = fnArity(impl.Type)
		}
		return arity == prior.Arity && alphaEqual(prior.Type, impl.Type) && prior.MethodName == impl.MethodName
	case MemberLet:
		if impl.Kind != MemberFn && impl.Kind != MemberLet {
			return false
		}
		return alphaEqual(prior.Type, impl.Type)
	case MemberType:
		if impl.Kind != MemberType || prior.TParams != impl.TParams {
			return false
		}
		if _, ok := prior.Body.(*check.AbstractType); ok {
			return false
		}
		return typeBodiesEqual(prior.Body, impl.Body)
	default:
		panic("unreachable")
	}
}

// typeBodiesEqual is the silent form of checkTypeMember's body
// comparison. Diagnostics-oriented comparison cannot be reused here:
// type members carry their shape in Body and leave Member.Type nil.
func typeBodiesEqual(a, b check.TypeBody) bool {
	switch a := a.(type) {
	case *check.SumType:
		bb, ok := b.(*check.SumType)
		if !ok || len(a.Variants) != len(bb.Variants) {
			return false
		}
		for i := range a.Variants {
			an, bn := "", ""
			if a.Variants[i].Sym != nil {
				an = a.Variants[i].Sym.Name
			}
			if bb.Variants[i].Sym != nil {
				bn = bb.Variants[i].Sym.Name
			}
			if an != bn || !typeFieldsEqual(a.Variants[i].Fields, bb.Variants[i].Fields) {
				return false
			}
		}
		return true
	case *check.RecordType:
		bb, ok := b.(*check.RecordType)
		return ok && typeFieldsEqual(a.Fields, bb.Fields)
	case *check.AliasType:
		bb, ok := b.(*check.AliasType)
		return ok && alphaEqual(a.Type, bb.Type)
	case *check.AbstractType:
		_, ok := b.(*check.AbstractType)
		return ok
	case nil:
		return b == nil
	default:
		panic("unreachable")
	}
}

func typeFieldsEqual(a, b []check.TField) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if fieldParamName(a[i]) != fieldParamName(b[i]) || a[i].Tag != b[i].Tag || !alphaEqual(a[i].Type, b[i].Type) {
			return false
		}
	}
	return true
}

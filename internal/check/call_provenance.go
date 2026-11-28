package check

import (
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
)

// callParamProvenance maps flattened callee parameter indexes to the
// declaration spans that directly state their expected types. Only a
// statically resolved Gom fn or constructor can own such a span; Go
// callees, function values, methods, and builtin constructors have no
// usable .gom/.gomi declaration surface here.
func (c *checker) callParamProvenance(callee *resolve.Symbol) []diag.Span {
	if callee == nil {
		return nil
	}
	switch callee.Kind {
	case resolve.KindFunc:
		decl, ok := callee.Def.(*syntax.FnDecl)
		if !ok || decl.Method {
			return nil
		}
		return fnParamProvenance(decl)
	case resolve.KindCtor:
		vi := c.ctors[callee]
		if vi == nil {
			return nil
		}
		out := make([]diag.Span, len(vi.fields))
		for i, f := range vi.fields {
			if !usesTypeParam(f.typ, vi.parent.params) {
				out[i] = f.sp
			}
		}
		return out
	default:
		return nil
	}
}

func fnParamProvenance(decl *syntax.FnDecl) []diag.Span {
	var out []diag.Span
	add := func(t syntax.TypeExpr) {
		if t != nil && !syntaxTypeHasVar(t) {
			out = append(out, t.Span())
		} else {
			out = append(out, diag.Span{})
		}
	}
	for _, p := range decl.Params {
		add(p.Type)
	}
	for ret := decl.Ret; ret != nil; {
		fn, ok := ret.(*syntax.TypeFn)
		if !ok {
			break
		}
		for _, p := range fn.Params {
			add(p.Type)
		}
		ret = fn.Ret
	}
	return out
}

func syntaxTypeHasVar(t syntax.TypeExpr) bool {
	switch t := t.(type) {
	case *syntax.TypeVar:
		return true
	case *syntax.TypeName:
		return false
	case *syntax.TypeApp:
		if syntaxTypeHasVar(t.Ctor) {
			return true
		}
		for _, a := range t.Args {
			if syntaxTypeHasVar(a) {
				return true
			}
		}
		return false
	case *syntax.TypeFn:
		for _, p := range t.Params {
			if syntaxTypeHasVar(p.Type) {
				return true
			}
		}
		return syntaxTypeHasVar(t.Ret)
	case *syntax.TypeTuple:
		for _, e := range t.Elems {
			if syntaxTypeHasVar(e) {
				return true
			}
		}
		return false
	case *syntax.TypeRecord:
		for _, f := range t.Fields {
			if f.Type != nil && syntaxTypeHasVar(f.Type) {
				return true
			}
		}
		return false
	default:
		panic("unreachable")
	}
}

func provenanceAt(spans []diag.Span, pi int) diag.Span {
	if pi < 0 || pi >= len(spans) {
		return diag.Span{}
	}
	return spans[pi]
}

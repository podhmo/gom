package codegen

import (
	"fmt"
	"go/ast"
	"slices"

	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/types"
)

// This file renders types.Type values as Go type expressions — the
// mechanical mapping of docs/design.md section 4 and spec section
// 8.3:
//
//	Unit → struct{}   Bool → bool   Int/Int64 → int64   Int32 → int32
//	Float → float64   Char → rune   String → string     GoError → error
//	List a → list.List[A]        Option a → option.Option[A]
//	Result a e → result.Result[T, E]          Task a → rt.Task[A]
//	Ref a / Ptr a → *T           Array a / Go.Slice a → []T    View a → list.View[A]
//	Chan a → chan T  RecvChan a → <-chan T   SendChan a → chan<- T
//	Go.Map k v → map[K]V         (a, b) → rt.TupleN[A, B]
//	T1 -> .. -> R → func(T1) func(T2) ... R  Go named → pkg.Name
//	type var → A/E/T0            declared type → Name[args]

// goType renders a types.Type as a Go type expression.
func (g *gen) goType(t types.Type) ast.Expr {
	switch t := t.(type) {
	case *types.Con:
		return g.conType(t)
	case *types.Var:
		return ast.NewIdent(typeParamName(t.Name, t.ID))
	case *types.Meta:
		if t.Bound() {
			if sol := t.Solution(); sol != nil {
				return g.goType(sol)
			}
		}
		panic(fmt.Sprintf("codegen: unsolved meta ?%d reached codegen", t.ID))
	case *types.Func:
		return g.funcType(t)
	case *types.Tuple:
		return g.tupleType(t)
	case *types.Go:
		return g.goRefType(t)
	default:
		panic("unreachable")
	}
}

// goTypeArgs renders `[A, B]` type arguments, or nil when empty.
func (g *gen) goTypeArgs(args []types.Type) []ast.Expr {
	if len(args) == 0 {
		return nil
	}
	out := make([]ast.Expr, len(args))
	for i, a := range args {
		out[i] = g.goType(a)
	}
	return out
}

// conType renders a nominal constructor application.
func (g *gen) conType(c *types.Con) ast.Expr {
	if c.Qual == "Go" {
		switch c.Name {
		case "Slice":
			return &ast.ArrayType{Elt: g.goType(c.Args[0])}
		case "Map":
			return &ast.MapType{Key: g.goType(c.Args[0]), Value: g.goType(c.Args[1])}
		case "Int":
			// The Go-side `int` — distinct from Gom `Int` (int64).
			return ast.NewIdent("int")
		case "Uint":
			// The Go-side `uint` — distinct from Gom `Uint` (uint64).
			return ast.NewIdent("uint")
		case "Uintptr":
			// The raw Go-side `uintptr`, used only by compiler-owned narrow bridges.
			return ast.NewIdent("uintptr")
		case "Any":
			return ast.NewIdent("any")
		default:
			if n, ok := types.GoFuncArity(c.Name); ok {
				// `Go.FuncN` — the flat Go func type: args are the
				// N raw parameters then the raw results.
				return g.goFuncType(n, c.Args)
			}
			panic(fmt.Sprintf("codegen: unknown Go namespace type %q", c.Name))
		}
	}

	if c.Qual == "" && !g.localT[c.Name] {
		switch builtinConKind(c.Name) {
		case conUnit:
			// A real ast.StructType with an empty FieldList prints
			// `struct {\n}` — the identifier spelling prints the
			// canonical `struct{}`.
			return ast.NewIdent("struct{}")
		case conSimple:
			return ast.NewIdent(simpleBuiltinName(c.Name))
		case conInt64:
			return ast.NewIdent("int64")
		case conUint64:
			return ast.NewIdent("uint64")
		case conError:
			return ast.NewIdent("error")
		case conList:
			return &ast.IndexExpr{X: ast.NewIdent(g.pkgQual(listPath) + "List"),
				Index: g.goType(c.Args[0])}
		case conOption:
			return &ast.IndexExpr{X: ast.NewIdent(g.pkgQual(optionPath) + "Option"),
				Index: g.goType(c.Args[0])}
		case conResult:
			return &ast.IndexListExpr{X: ast.NewIdent(g.pkgQual(resultPath) + "Result"),
				Indices: g.goTypeArgs(c.Args)}
		case conPtr:
			return &ast.StarExpr{X: g.goType(c.Args[0])}
		case conSlice:
			return &ast.ArrayType{Elt: g.goType(c.Args[0])}
		case conChan:
			return &ast.ChanType{Dir: ast.SEND | ast.RECV, Value: g.goType(c.Args[0])}
		case conRecvChan:
			return &ast.ChanType{Dir: ast.RECV, Value: g.goType(c.Args[0])}
		case conSendChan:
			return &ast.ChanType{Dir: ast.SEND, Value: g.goType(c.Args[0])}
		case conTask:
			return &ast.IndexExpr{X: ast.NewIdent(g.pkgQual(rtPath) + "Task"),
				Index: g.goType(c.Args[0])}
		case conScope:
			return &ast.StarExpr{X: ast.NewIdent(g.pkgQual(rtPath) + "Scope")}
		case conView:
			return &ast.IndexExpr{X: ast.NewIdent(g.pkgQual(listPath) + "View"),
				Index: g.goType(c.Args[0])}
		case conOther:
			// a builtin-scope type codegen does not know: fall
			// through to the plain name
		}
	}

	// Local (Qual == "") or package-qualified (Qual == path) nominal
	// type: Name or pkg.Name, with type arguments when applied. Local
	// names come from the unit's visibility-aware emission table —
	// implementation-only types are package-private. Imported types are
	// public by construction (their .gomi is the only visible surface),
	// so they keep the exported spelling.
	name := exportName(c.Name)
	if c.Qual == "" {
		if n, ok := g.typeNames[c.Name]; ok {
			name = n
		} else if g.localT[c.Name] {
			name = core.PrivateTypeName(c.Name)
		}
	}
	var x ast.Expr = ast.NewIdent(name)
	if c.Qual != "" {
		x = g.qualIdent(c.Qual, name)
	}
	switch len(c.Args) {
	case 0:
		return x
	case 1:
		return &ast.IndexExpr{X: x, Index: g.goType(c.Args[0])}
	default:
		return &ast.IndexListExpr{X: x, Indices: g.goTypeArgs(c.Args)}
	}
}

// goRefType renders a Go-interop type handle (types.Go): the named
// type or interface `path.Name[args]`. Alias transparency is a type
// identity fact, not a license to spell an unimportable target, so a
// recorded public alias spelling wins over the canonical ref.
func (g *gen) goRefType(t *types.Go) ast.Expr {
	ref := t.EmissionRef()
	x := g.qualIdent(ref.Path, ref.Name)
	args := g.goTypeArgs(t.Args)
	switch len(args) {
	case 0:
		return x
	case 1:
		return &ast.IndexExpr{X: x, Index: args[0]}
	default:
		return &ast.IndexListExpr{X: x, Indices: args}
	}
}

// funcType renders a Gom function type in the canonical value
// representation: one Go func per arrow — `func(T1) func(T2) ... R`.
// The representation is a pure function of the *flattened* arrow
// chain, so every spelling types.Equal identifies — `A -> B -> R`,
// `A -> (B -> R)`, `Func{[A,B],R}` — renders to the same Go type and
// no boundary adapter ever stands between them. Labels are erased;
// parameter order is declaration order. Function *declarations* keep
// their declared arity on top of this residual shape — see
// docs/decisions/2026-11-02-function-value-representation.md.
func (g *gen) funcType(f *types.Func) ast.Expr {
	ret := g.goType(f.Ret)
	if len(f.Params) == 0 {
		return &ast.FuncType{
			Params:  &ast.FieldList{},
			Results: &ast.FieldList{List: []*ast.Field{{Type: ret}}},
		}
	}
	for _, v := range slices.Backward(f.Params) {
		ret = &ast.FuncType{
			Params:  &ast.FieldList{List: []*ast.Field{{Type: g.goType(v.Type)}}},
			Results: &ast.FieldList{List: []*ast.Field{{Type: ret}}},
		}
	}
	return ret
}

// flatParamArity counts a type's whole arrow chain — the flat
// arity a declaration parameter of function type carries when ≥ 2
// (docs/decisions/2026-11-18-flat-fn-params.md).
func flatArity(t types.Type) int {
	n := 0
	for {
		fs, ok := types.Chase(t).(*types.Func)
		if !ok {
			return n
		}
		n += len(fs.Params)
		t = fs.Ret
	}
}

// flatArrow decomposes an arrow type's whole chain — params then
// the non-function return.
func flatArrow(t types.Type) ([]types.FuncParam, types.Type) {
	var ps []types.FuncParam
	for {
		fs, ok := types.Chase(t).(*types.Func)
		if !ok {
			return ps, types.Chase(t)
		}
		ps = append(ps, fs.Params...)
		t = fs.Ret
	}
}

// flatFuncType renders a ≥2-arrow gom function type's flat
// declaration repr — `func(T1', ..., Tk') R'`.
func (g *gen) flatFuncType(t types.Type) ast.Expr {
	ps, ret := flatArrow(t)
	ft := &ast.FuncType{Params: &ast.FieldList{}}
	for _, p := range ps {
		ft.Params.List = append(ft.Params.List, &ast.Field{Type: g.goType(p.Type)})
	}
	ft.Results = &ast.FieldList{List: []*ast.Field{{Type: g.goType(ret)}}}
	return ft
}

// goFuncType renders `Go.FuncN args` as the flat `func(p...) (r...)`.
func (g *gen) goFuncType(n int, args []types.Type) ast.Expr {
	ft := &ast.FuncType{Params: &ast.FieldList{}}
	for _, a := range args[:min(n, len(args))] {
		ft.Params.List = append(ft.Params.List, &ast.Field{Type: g.goType(a)})
	}
	if len(args) > n {
		ft.Results = &ast.FieldList{}
		for _, a := range args[n:] {
			ft.Results.List = append(ft.Results.List, &ast.Field{Type: g.goType(a)})
		}
	}
	return ft
}

// tupleType renders `(A, B, ...)` as rt.TupleN[A, B, ...]. rt has
// tuples only up to Tuple8 — a wider spelled tuple (the arity cap
// applies to Go multi-value results, not to source-written tuple
// types) emits as an anonymous struct with the same V-fields, so
// construction and `.Vn` access keep working unchanged.
func (g *gen) tupleType(t *types.Tuple) ast.Expr {
	if len(t.Elems) > 8 {
		fields := make([]*ast.Field, len(t.Elems))
		for i, e := range t.Elems {
			fields[i] = &ast.Field{
				Names: []*ast.Ident{ast.NewIdent(fmt.Sprintf("V%d", i))},
				Type:  g.goType(e),
			}
		}
		return &ast.StructType{Fields: &ast.FieldList{List: fields}}
	}
	x := ast.NewIdent(fmt.Sprintf("%sTuple%d", g.pkgQual(rtPath), len(t.Elems)))
	args := g.goTypeArgs(t.Elems)
	if len(args) == 1 {
		return &ast.IndexExpr{X: x, Index: args[0]}
	}
	return &ast.IndexListExpr{X: x, Indices: args}
}

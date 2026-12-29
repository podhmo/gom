package goimport

import (
	"go/token"
	"go/types"

	"github.com/podhmo/gom/internal/check"
	gt "github.com/podhmo/gom/internal/types"
)

// GoSatisfies is the check.GoConstraintSource answer for the
// widened constraint set of spec section 8.5 — the structural
// `~[]E`/`~map[K]V` shapes and the concrete-term unions. The
// judgment runs on the same boundaryType mapping the signature
// binding uses: `bt.Underlying()` is what a named slice or map
// repr contributes to a `~` term, and an unmappable argument
// (a function value, an unsolved meta, an instantiated type
// with an unmappable type argument) fails rather than guesses — the emitted instantiation must
// type-check under Go's rules, so honesty is a rejection.
func (l *Loader) GoSatisfies(targs []gt.Type, i int, c check.GoConstraint) check.GoVerdict {
	l.mu.Lock()
	defer l.mu.Unlock()
	if i < 0 || i >= len(targs) {
		return check.GoVerdictNo
	}
	bt := l.boundaryType(targs[i])
	if bt == nil && c.Kind != check.GoConstraintUnion {
		// The argument does not map at all — a `Go.Slice`/`Go.Map`/
		// `List` over a Gom-declared element, but also a function
		// value or an unsolved meta. Unproven defers to the
		// checker's Gom-side element comparison rather than
		// claiming the constraint fails (decision
		// 2026-11-23-goslice-gom-elem). A union may still have an
		// exact type-parameter term the Gom-identity comparison can
		// judge, so its nil case is decided inside that loop.
		return check.GoVerdictUnproven
	}
	switch c.Kind {
	case check.GoConstraintSlice:
		s, ok := bt.Underlying().(*types.Slice)
		if !ok || c.Elem < 0 || c.Elem >= len(targs) {
			return check.GoVerdictNo
		}
		el := l.boundaryType(targs[c.Elem])
		// `~[]E` holds when the argument's underlying is a slice
		// of E — a named element on either side must match by
		// identity, not underlying: `[]int` does not admit
		// `E := MyInt`.
		if el == nil {
			return check.GoVerdictUnproven
		}
		if types.Identical(s.Elem(), el) {
			return check.GoVerdictYes
		}
		return check.GoVerdictNo
	case check.GoConstraintMap:
		m, ok := bt.Underlying().(*types.Map)
		if !ok || c.Key < 0 || c.Key >= len(targs) || c.Val < 0 || c.Val >= len(targs) {
			return check.GoVerdictNo
		}
		k, v := l.boundaryType(targs[c.Key]), l.boundaryType(targs[c.Val])
		if k == nil || v == nil {
			return check.GoVerdictUnproven
		}
		if types.Identical(m.Key(), k) && types.Identical(m.Elem(), v) {
			return check.GoVerdictYes
		}
		return check.GoVerdictNo
	case check.GoConstraintUnion:
		// A `List` argument never satisfies a union term over a
		// slice or map underlying: the emitted type argument is
		// the named `list.List[T]`, which no `[]T`-spelled term
		// admits — and even the `~[]T` spelling it *would* pass is
		// unsafe, since the verbatim call hands the callee the
		// List's backing to mutate. `Go.Slice`/`Go.Map` spell
		// anonymously and keep the honest check.
		isList := false
		if con, ok := gt.Chase(targs[i]).(*gt.Con); ok {
			isList = con.Qual == "" && con.Name == "List"
		}
		for _, tm := range c.Terms {
			if hasTypeParam(tm.Type) {
				// Type-parameter terms are exact-only by admission.
				// Go identity is primary where the boundary can spell
				// both sides; Gom identity is a sound stricter fallback
				// for declared Gom types the loader cannot spell.
				if tm.Approx {
					continue
				}
				// The Go-identity check is the primary judgment for
				// representations the boundary can reconstruct. The
				// stricter Gom-identity comparison below extends the
				// same exact-term judgment to arguments containing
				// declared Gom types, whose generated package identity
				// the loader cannot spell.
				// Type arguments are identity positions: a Gom List
				// spells the named list.List there, not its underlying
				// slice. boundaryTypeOf's nested mode is therefore the
				// exact representation both for the constrained
				// argument and for arguments substituted into the term.
				btExact := l.boundaryTypeOf(targs[i], true)
				if want, ok := l.typeParamTermGoType(tm.Type, targs); ok && btExact != nil && types.Identical(btExact, want) {
					return check.GoVerdictYes
				}
				if want, ok := l.typeParamTermGomType(tm.Type, targs); ok && gt.Equal(want, targs[i]) {
					return check.GoVerdictYes
				}
				continue
			}
			switch tm.Type.Underlying().(type) {
			case *types.Slice, *types.Map:
				if isList {
					continue
				}
			}
			if bt == nil {
				continue
			}
			if tm.Approx {
				if types.Identical(bt.Underlying(), tm.Type.Underlying()) {
					return check.GoVerdictYes
				}
			} else if types.Identical(bt, tm.Type) {
				return check.GoVerdictYes
			}
		}
		if bt == nil {
			return check.GoVerdictUnproven
		}
		return check.GoVerdictNo
	case check.GoConstraintAny, check.GoConstraintComparable:
		// The comparable and any kinds are judged checker-side;
		// they never reach the oracle.
		return check.GoVerdictNo
	default:
		return check.GoVerdictNo
	}
}

// GoConstraintTermType implements check.GoConstraintTermSource. The
// checker uses the Gom-space spelling only for the narrow exact-union
// forward inference; final membership validation still uses GoSatisfies.
func (l *Loader) GoConstraintTermType(targs []gt.Type, term check.GoUnionTerm) (gt.Type, bool, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	refs := map[types.Object]int{}
	collectTypeParamObjects(term.Type, refs)
	if len(refs) == 0 {
		out, reason := l.mapType(term.Type, true, false)
		return out, false, reason == ""
	}
	out, ok := l.typeParamTermGomType(term.Type, targs)
	return out, true, ok
}

// typeParamTermGoType substitutes the call's solved type arguments
// into an exact union term and reconstructs the corresponding
// go/types identity. Only the admitted slice/pointer/signature/named
// family reaches here; concrete subterms are reused unchanged.
func (l *Loader) typeParamTermGoType(term types.Type, targs []gt.Type) (types.Type, bool) {
	refs := map[types.Object]int{}
	collectTypeParamObjects(term, refs)
	if len(refs) == 0 {
		return nil, false
	}
	subst := map[int]types.Type{}
	for _, index := range refs {
		if index < 0 || index >= len(targs) {
			return nil, false
		}
		bt := l.boundaryTypeOf(targs[index], true)
		if bt == nil {
			// Another term may be mappable, and the Gom-identity
			// fallback handles declared Gom types. This is not a
			// negative proof by itself.
			continue
		}
		subst[index] = bt
	}
	return substituteTypeParamTerm(term, subst)
}

func substituteTypeParamTerm(t types.Type, subst map[int]types.Type) (types.Type, bool) {
	if !hasTypeParam(t) {
		return t, true
	}
	switch t := t.(type) {
	case *types.TypeParam:
		bt, ok := subst[t.Index()]
		return bt, ok
	case *types.Slice:
		el, ok := substituteTypeParamTerm(t.Elem(), subst)
		if !ok {
			return nil, false
		}
		return types.NewSlice(el), true
	case *types.Pointer:
		el, ok := substituteTypeParamTerm(t.Elem(), subst)
		if !ok {
			return nil, false
		}
		return types.NewPointer(el), true
	case *types.Signature:
		if t.Variadic() || t.TypeParams().Len() > 0 || t.RecvTypeParams().Len() > 0 {
			return nil, false
		}
		params, ok := substituteTypeParamTuple(t.Params(), subst)
		if !ok {
			return nil, false
		}
		results, ok := substituteTypeParamTuple(t.Results(), subst)
		if !ok {
			return nil, false
		}
		return types.NewSignatureType(nil, nil, nil, params, results, false), true
	case *types.Tuple:
		return substituteTypeParamTuple(t, subst)
	case *types.Named:
		return instantiateTypeParamTerm(t.TypeArgs(), t.Origin(), subst)
	case *types.Alias:
		return instantiateTypeParamTerm(t.TypeArgs(), t.Origin(), subst)
	default:
		return nil, false
	}
}

func substituteTypeParamTuple(t *types.Tuple, subst map[int]types.Type) (*types.Tuple, bool) {
	vars := make([]*types.Var, 0, t.Len())
	for i := 0; i < t.Len(); i++ {
		v := t.At(i)
		vt, ok := substituteTypeParamTerm(v.Type(), subst)
		if !ok {
			return nil, false
		}
		vars = append(vars, types.NewVar(token.NoPos, nil, "", vt))
	}
	return types.NewTuple(vars...), true
}

func instantiateTypeParamTerm(args *types.TypeList, origin types.Type, subst map[int]types.Type) (types.Type, bool) {
	if args == nil || args.Len() == 0 {
		return nil, false
	}
	out := make([]types.Type, args.Len())
	for i := 0; i < args.Len(); i++ {
		a, ok := substituteTypeParamTerm(args.At(i), subst)
		if !ok {
			return nil, false
		}
		out[i] = a
	}
	inst, err := types.Instantiate(nil, origin, out, true)
	if err != nil {
		return nil, false
	}
	return inst, true
}

// typeParamTermGomType spells an exact union term containing type
// parameters in the Gom type space after substituting the call's
// solved type arguments. The ordinary boundary mapper already knows
// how the slice/callback/named shapes emit; installing the solved
// arguments as the TypeParam meanings reuses that mapping instead of
// growing a second type evaluator.
func (l *Loader) typeParamTermGomType(term types.Type, targs []gt.Type) (gt.Type, bool) {
	refs := map[types.Object]int{}
	collectTypeParamObjects(term, refs)
	if len(refs) == 0 {
		return nil, false
	}
	prev := l.tps
	l.tps = map[types.Object]gt.Type{}
	defer func() { l.tps = prev }()
	for obj, index := range refs {
		if index < 0 || index >= len(targs) {
			return nil, false
		}
		l.tps[obj] = gt.Chase(targs[index])
	}
	out, reason := l.mapType(term, true, false)
	if reason != "" {
		return nil, false
	}
	return out, true
}

// collectTypeParamObjects records each type-parameter object by its
// declared-order index. The traversal is broader than the admitted
// mixed-union family so an unexpected nested shape fails closed rather
// than silently dropping a reference.
func collectTypeParamObjects(t types.Type, out map[types.Object]int) {
	switch t := t.(type) {
	case *types.TypeParam:
		out[t.Obj()] = t.Index()
	case *types.Slice:
		collectTypeParamObjects(t.Elem(), out)
	case *types.Array:
		collectTypeParamObjects(t.Elem(), out)
	case *types.Pointer:
		collectTypeParamObjects(t.Elem(), out)
	case *types.Chan:
		collectTypeParamObjects(t.Elem(), out)
	case *types.Map:
		collectTypeParamObjects(t.Key(), out)
		collectTypeParamObjects(t.Elem(), out)
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			collectTypeParamObjects(t.Field(i).Type(), out)
		}
	case *types.Tuple:
		for i := 0; i < t.Len(); i++ {
			collectTypeParamObjects(t.At(i).Type(), out)
		}
	case *types.Signature:
		collectTypeParamObjects(t.Params(), out)
		collectTypeParamObjects(t.Results(), out)
	case *types.Union:
		for i := 0; i < t.Len(); i++ {
			collectTypeParamObjects(t.Term(i).Type(), out)
		}
	case *types.Named:
		if args := t.TypeArgs(); args != nil {
			for i := 0; i < args.Len(); i++ {
				collectTypeParamObjects(args.At(i), out)
			}
		}
	case *types.Alias:
		if args := t.TypeArgs(); args != nil {
			for i := 0; i < args.Len(); i++ {
				collectTypeParamObjects(args.At(i), out)
			}
		}
	case *types.Basic, *types.Interface:
	case nil:
	default:
	}
}

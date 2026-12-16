package check

import (
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
)

const (
	selectorCallParenHint    = "the () after a selector argument belongs to the outer application; wrap the selector call in parentheses, for example f (x.M ())"
	negativeLiteralParenHint = "a negative literal cannot start an application argument; wrap it in parentheses, for example f x (-1)"
)

type diagnosticNoteCtx struct {
	sp   diag.Span
	note string
}

func (c *checker) pushDiagnosticNote(sp diag.Span, note string) {
	c.diagnosticNoteCtx = append(c.diagnosticNoteCtx, diagnosticNoteCtx{sp: sp, note: note})
}

func (c *checker) popDiagnosticNote() {
	c.diagnosticNoteCtx = c.diagnosticNoteCtx[:len(c.diagnosticNoteCtx)-1]
}

func negativeLiteralApplicationShape(e *syntax.Binary) bool {
	if e.Op != syntax.BinSub {
		return false
	}
	if _, ok := e.X.(*syntax.Apply); !ok {
		return false
	}
	// The mistake shape is a positive literal lexed immediately after
	// the minus (`f x -1`): exactly one separator before the operator
	// and no separator after it. `f x- 1` and `f x - 1` stay ordinary
	// subtraction.
	if !e.OpSp.Valid() || e.OpSp.Start-e.X.Span().End != 1 || e.Y.Span().Start != e.OpSp.End {
		return false
	}
	lit, ok := e.Y.(*syntax.Lit)
	return ok && (lit.Kind == syntax.LitInt || lit.Kind == syntax.LitFloat)
}

func negativeLiteralTestBodyShape(body syntax.Expr) bool {
	b, ok := body.(*syntax.Block)
	if !ok || len(b.Stmts) == 0 {
		return false
	}
	tail, ok := b.Stmts[len(b.Stmts)-1].(*syntax.Binary)
	return ok && negativeLiteralApplicationShape(tail)
}

func negativeLiteralTypedBodyShape(body Expr) bool {
	b, ok := body.(*Block)
	if !ok || len(b.Stmts) == 0 {
		return false
	}
	tail, ok := b.Stmts[len(b.Stmts)-1].(*Binary)
	if !ok || tail.Op != syntax.BinSub {
		return false
	}
	_, ok = types.Chase(tail.X.Type()).(*types.Func)
	return ok
}

func typeContainsOrEqual(root, needle types.Type) bool {
	if types.Equal(types.Chase(root), types.Chase(needle)) {
		return true
	}
	return properTypeContains(root, needle)
}

func properTypeContains(root, needle types.Type) bool {
	root = types.Chase(root)
	if types.Equal(root, types.Chase(needle)) {
		return false
	}
	switch t := root.(type) {
	case *types.Var, *types.Meta:
		return false
	case *types.Con:
		for _, a := range t.Args {
			if typeContainsOrEqual(a, needle) {
				return true
			}
		}
		return false
	case *types.Func:
		for _, p := range t.Params {
			if typeContainsOrEqual(p.Type, needle) {
				return true
			}
		}
		return typeContainsOrEqual(t.Ret, needle)
	case *types.Tuple:
		for _, e := range t.Elems {
			if typeContainsOrEqual(e, needle) {
				return true
			}
		}
		return false
	case *types.Go:
		for _, a := range t.Args {
			if typeContainsOrEqual(a, needle) {
				return true
			}
		}
		return false
	default:
		panic("unreachable")
	}
}

func syntaxArgIndexByValueSpan(args []syntax.Arg, sp diag.Span) int {
	for i, a := range args {
		if a.Value != nil && a.Value.Span() == sp {
			return i
		}
	}
	return -1
}

func typedArgIndexByValueSpan(args []Arg, sp diag.Span) int {
	for i, a := range args {
		if a.Value != nil && a.Value.Span() == sp {
			return i
		}
	}
	return -1
}

// selectorZeroArgParenHint is the surface application shape
// `f x.M ()` whose type judgment waits for inference. value is the
// typed form of the selector argument; ret is the callee result the
// extra unit argument over-applies.
type selectorZeroArgParenHint struct {
	sp    diag.Span
	value Expr
	ret   types.Type
}

func selectorZeroArgParenHintCandidate(e *syntax.Apply, out *Apply, extraIdx []int, ret types.Type) (selectorZeroArgParenHint, bool) {
	for _, idx := range extraIdx {
		if idx < 0 || idx >= len(out.Args) || out.Args[idx].Label != "" || out.Args[idx].Spread || out.Args[idx].Value == nil {
			continue
		}
		// Record spread expansion changes the typed argument count, so map
		// the semantic extra argument back to its surface argument by the
		// value span before looking at the adjacent selector.
		synIdx := syntaxArgIndexByValueSpan(e.Args, out.Args[idx].Value.Span())
		if synIdx <= 0 {
			continue
		}
		extraArg := e.Args[synIdx]
		prevArg := e.Args[synIdx-1]
		if extraArg.Label != nil || extraArg.Spread || prevArg.Label != nil || prevArg.Spread {
			continue
		}
		lit, ok := extraArg.Value.(*syntax.Lit)
		if !ok || lit.Kind != syntax.LitUnit {
			continue
		}
		if _, ok := prevArg.Value.(*syntax.Select); !ok {
			continue
		}
		typedPrevIdx := typedArgIndexByValueSpan(out.Args, prevArg.Value.Span())
		if typedPrevIdx < 0 || out.Args[typedPrevIdx].Value == nil {
			continue
		}
		return selectorZeroArgParenHint{
			sp:    extraArg.Value.Span(),
			value: out.Args[typedPrevIdx].Value,
			ret:   ret,
		}, true
	}
	return selectorZeroArgParenHint{}, false
}

// selectorHintValueType judges the selector's own type rather than the
// conformance view an application parameter wrapped around it. A
// deferred member keeps a standing meta that the use site may pin to a
// conflicting type, so its resolved member signature is recorded
// separately when revisitSelects discovers it.
func (c *checker) selectorHintValueType(x Expr) types.Type {
	for {
		as, ok := x.(*Ascribe)
		if !ok {
			break
		}
		x = as.X
	}
	if me, ok := x.(*MemberExpr); ok {
		if typ, deferred := c.resolvedMemberTypes[me]; deferred {
			if typ == nil {
				return nil
			}
			return typ
		}
	}
	return x.Type()
}

// noteMismatchAt adds note to the most recent E0401 at sp. The
// selector hint is attached only when the over-application mismatch
// actually survived recovery; otherwise there is no orphaned hint.
func (c *checker) noteMismatchAt(sp diag.Span, note string) {
	for i := len(c.diags) - 1; i >= 0; i-- {
		if c.diags[i].Code == "E0401" && c.diags[i].Span == sp {
			c.diags[i] = c.diags[i].AddNote(note)
			return
		}
	}
}

// addSelectorZeroArgParenHints attaches the selector application hint
// after inference has settled. The exact surface shape is recognized
// while checking the application; the zero-parameter-function judgment
// waits here because a deferred member's receiver may be pinned only by
// the enclosing call.
func (c *checker) addSelectorZeroArgParenHints() {
	for _, h := range c.pendingSelectorHints {
		typ := c.selectorHintValueType(h.value)
		if typ == nil {
			continue
		}
		fn, ok := types.Chase(typ).(*types.Func)
		if !ok || len(fn.Params) != 0 {
			continue
		}
		if !properTypeContains(h.ret, typ) {
			continue
		}
		c.noteMismatchAt(h.sp, selectorCallParenHint)
	}
}

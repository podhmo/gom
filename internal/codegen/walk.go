package codegen

import (
	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/resolve"
)

// This file walks a Core IR file to collect names — every binder in
// the file registers its emitted identifier so generated temporaries
// (escape err vars, record-update copies, select receive pairs,
// type-switch guards) can never collide with a user name.

// walkDeclBinders calls fn on every *core.Bind in one declaration —
// parameters before their body, lets in order, nested arms and
// closures as encountered.
func walkDeclBinders(d core.Decl, fn func(*core.Bind)) {
	switch d := d.(type) {
	case *core.FuncDecl:
		walkFunc(d.Fn, fn)
	case *core.VarDecl:
		walkBody(d.Body, fn)
	case *core.TestDecl:
		walkFunc(d.Fn, fn)
	case *core.TypeDecl:
		// type declarations introduce no value binders
	default:
		panic("unreachable")
	}
}

func walkFunc(fn *core.Func, f func(*core.Bind)) {
	if fn == nil {
		return
	}
	for _, b := range fn.Params {
		f(b)
	}
	walkBody(fn.Body, f)
}

func walkBody(b *core.Body, f func(*core.Bind)) {
	if b == nil {
		return
	}
	for _, l := range b.Lets {
		f(l.Name)
		walkExpr(l.X, f)
	}
	walkExpr(b.Tail, f)
}

func walkExpr(e core.Expr, f func(*core.Bind)) {
	switch e := e.(type) {
	case *core.Closure:
		walkFunc(e.Fn, f)
	case *core.GoFunc:
		// The flat parameters are binders local to the literal.
		for _, b := range e.Params {
			f(b)
		}
	case *core.Uncurry:
		walkExpr(e.X, f)
	case *core.If:
		walkBody(e.Then, f)
		walkBody(e.Else, f)
	case *core.Match:
		walkDTree(e.Tree, f)
	case *core.SelectExpr:
		for _, a := range e.Arms {
			walkSelArm(a, f)
		}
	case *core.Spawn:
		walkBody(e.Body, f)
	case *core.ForRange:
		f(e.Elem)
		walkBody(e.Body, f)
	case *core.Var, *core.Lit, *core.FuncRef, *core.CtorRef,
		*core.GoFuncRef, *core.FieldGet,
		*core.Unary, *core.Binary, *core.Equal,
		*core.CallDirect, *core.CallFunc, *core.CallGo, *core.CallBuiltin,
		*core.CtorApp, *core.TupleNew, *core.ListNew,
		*core.RecordNew, *core.RecordUpdate, *core.Conv, *core.FieldSet,
		*core.TailCall, *core.EscapeResult, *core.EscapeCall,
		*core.ResultFromGo, *core.OptionFromGo, *core.TupleFromGo,
		*core.ErrorFromGo, *core.Defer, *core.TryAs:
		// Atoms, calls, conversions, records, escapes and tail
		// calls introduce no binders.
	default:
		panic("unreachable")
	}
}

func walkSelArm(a core.SelArm, f func(*core.Bind)) {
	switch a := a.(type) {
	case *core.SelRecv:
		f(a.Bind)
		walkBody(a.Body, f)
	case *core.SelSend:
		walkBody(a.Body, f)
	case *core.SelDefault:
		walkBody(a.Body, f)
	default:
		panic("unreachable")
	}
}

func walkDTree(t core.DTree, f func(*core.Bind)) {
	switch t := t.(type) {
	case *core.DLeaf:
		walkBody(t.Body, f)
	case *core.DGuard:
		walkDTree(t.Then, f)
		walkDTree(t.Else, f)
	case *core.DSwitch:
		for _, c := range t.Cases {
			for _, b := range c.Binds {
				f(b)
			}
			walkBody(c.Body, f)
		}
		if t.Default != nil {
			walkDTree(t.Default, f)
		}
	case *core.DPanic:
	default:
		panic("unreachable")
	}
}

// --- symbol use ---

// Go rejects a declared-and-never-used variable, so binders whose
// symbol is never referenced in their body are elided — a type-switch
// guard, a case payload, a select receive pair, a loop element. This
// is mechanical: the Core nodes declare what may be bound, and an
// unused symbol simply produces no Go variable (the construct already
// permits the unbound form).

// bindUsed reports whether the binder's symbol is referenced inside
// its scope — the body for case/receive arms and loops.
func bindUsed(b *core.Bind, body *core.Body) bool {
	if b == nil || b.Discard || b.Sym == nil {
		return false
	}
	return bodyUses(body, b.Sym)
}

func bodyUses(b *core.Body, sym *resolve.Symbol) bool {
	return bodyUsesFrom(b, sym, 0)
}

// bodyUsesFrom reports whether sym is referenced by the let's at or
// after index start, or by the tail — the scope of a binding at
// index start-1.
func bodyUsesFrom(b *core.Body, sym *resolve.Symbol, start int) bool {
	return bodyUseCountFrom(b, sym, start) != 0
}

// bodyUseCountFrom is bodyUsesFrom's counting form. Atom-inlining
// uses it to duplicate a projection only when the original binding
// has exactly one reference.
func bodyUseCountFrom(b *core.Body, sym *resolve.Symbol, start int) int {
	if b == nil {
		return 0
	}
	n := 0
	for _, l := range b.Lets[start:] {
		n += exprUseCount(l.X, sym)
	}
	return n + exprUseCount(b.Tail, sym)
}

func atomUseCount(a core.Atom, sym *resolve.Symbol) int {
	switch a := a.(type) {
	case *core.Var:
		if a.Sym == sym {
			return 1
		}
		return 0
	case *core.Lit:
		return 0
	case *core.FuncRef:
		if a.Sym == sym {
			return 1
		}
		return 0
	case *core.CtorRef:
		if a.Sym == sym {
			return 1
		}
		return 0
	case *core.GoFuncRef:
		if a.Recv != nil {
			return atomUseCount(a.Recv, sym)
		}
		return 0
	case *core.FieldGet:
		return atomUseCount(a.Recv, sym)
	default:
		panic("unreachable")
	}
}

func atomUses(a core.Atom, sym *resolve.Symbol) bool {
	return atomUseCount(a, sym) != 0
}

func atomsUseCount(as []core.Atom, sym *resolve.Symbol) int {
	n := 0
	for _, a := range as {
		n += atomUseCount(a, sym)
	}
	return n
}

func atomsUses(as []core.Atom, sym *resolve.Symbol) bool {
	return atomsUseCount(as, sym) != 0
}

func exprUseCount(e core.Expr, sym *resolve.Symbol) int {
	switch e := e.(type) {
	case *core.Var, *core.Lit, *core.FuncRef, *core.CtorRef,
		*core.GoFuncRef, *core.FieldGet:
		return atomUseCount(e.(core.Atom), sym)
	case *core.Closure:
		return funcUseCount(e.Fn, sym)
	case *core.GoFunc:
		n := atomUseCount(e.X, sym)
		for _, in := range e.In {
			n += exprUseCount(in, sym)
		}
		return n
	case *core.Uncurry:
		return exprUseCount(e.X, sym)
	case *core.CallDirect:
		return atomsUseCount(e.Args, sym)
	case *core.CtorApp:
		return atomsUseCount(e.Args, sym)
	case *core.CallFunc:
		return atomUseCount(e.Fn, sym) + atomsUseCount(e.Args, sym)
	case *core.CallGo:
		return callGoUseCount(e, sym)
	case *core.CallBuiltin:
		return atomsUseCount(e.Args, sym)
	case *core.Unary:
		return atomUseCount(e.X, sym)
	case *core.Binary:
		return atomUseCount(e.X, sym) + atomUseCount(e.Y, sym)
	case *core.Equal:
		return atomUseCount(e.X, sym) + atomUseCount(e.Y, sym)
	case *core.FieldSet:
		return atomUseCount(e.Recv, sym) + atomUseCount(e.Value, sym)
	case *core.If:
		return atomUseCount(e.Cond, sym) + bodyUseCount(e.Then, sym) + bodyUseCount(e.Else, sym)
	case *core.Match:
		return dtreeUseCount(e.Tree, sym)
	case *core.SelectExpr:
		n := 0
		for _, a := range e.Arms {
			n += selArmUseCount(a, sym)
		}
		return n
	case *core.Spawn:
		return bodyUseCount(e.Body, sym)
	case *core.Defer:
		if e.F != nil {
			return atomUseCount(e.F, sym)
		}
		return 0
	case *core.ForRange:
		return atomUseCount(e.Iter, sym) + bodyUseCount(e.Body, sym)
	case *core.TupleNew:
		return atomsUseCount(e.Elems, sym)
	case *core.ListNew:
		n := atomsUseCount(e.Elems, sym)
		if e.Rest != nil {
			n += atomUseCount(e.Rest, sym)
		}
		return n
	case *core.RecordNew:
		n := 0
		for _, f := range e.Fields {
			n += atomUseCount(f.Value, sym)
		}
		return n
	case *core.RecordUpdate:
		n := atomUseCount(e.Rec, sym)
		for _, f := range e.Fields {
			n += atomUseCount(f.Value, sym)
		}
		return n
	case *core.TailCall:
		return atomsUseCount(e.Args, sym) + atomsUseCount(e.Prepend, sym)
	case *core.EscapeResult:
		return atomUseCount(e.X, sym)
	case *core.EscapeCall:
		return callGoUseCount(e.Call, sym)
	case *core.ResultFromGo:
		return callGoUseCount(e.Call, sym)
	case *core.OptionFromGo:
		return callGoUseCount(e.Call, sym)
	case *core.TryAs:
		return atomUseCount(e.X, sym)
	case *core.TupleFromGo:
		return callGoUseCount(e.Call, sym)
	case *core.ErrorFromGo:
		return callGoUseCount(e.Call, sym)
	case *core.Conv:
		return atomUseCount(e.X, sym)
	default:
		panic("unreachable")
	}
}

func exprUses(e core.Expr, sym *resolve.Symbol) bool {
	return exprUseCount(e, sym) != 0
}

func bodyUseCount(b *core.Body, sym *resolve.Symbol) int {
	return bodyUseCountFrom(b, sym, 0)
}

func funcUseCount(fn *core.Func, sym *resolve.Symbol) int {
	if fn == nil {
		return 0
	}
	return bodyUseCount(fn.Body, sym)
}

func funcUses(fn *core.Func, sym *resolve.Symbol) bool {
	return funcUseCount(fn, sym) != 0
}

func callGoUseCount(c *core.CallGo, sym *resolve.Symbol) int {
	n := atomsUseCount(c.Args, sym)
	if c.Fn != nil {
		n += atomUseCount(c.Fn, sym)
	}
	if c.Recv != nil {
		n += atomUseCount(c.Recv, sym)
	}
	return n
}

func callGoUses(c *core.CallGo, sym *resolve.Symbol) bool {
	return callGoUseCount(c, sym) != 0
}

func selArmUseCount(a core.SelArm, sym *resolve.Symbol) int {
	switch a := a.(type) {
	case *core.SelRecv:
		return atomUseCount(a.Chan, sym) + bodyUseCount(a.Body, sym)
	case *core.SelSend:
		return atomUseCount(a.Chan, sym) + atomUseCount(a.Value, sym) + bodyUseCount(a.Body, sym)
	case *core.SelDefault:
		return bodyUseCount(a.Body, sym)
	default:
		panic("unreachable")
	}
}

func selArmUses(a core.SelArm, sym *resolve.Symbol) bool {
	return selArmUseCount(a, sym) != 0
}

func dtreeUseCount(t core.DTree, sym *resolve.Symbol) int {
	switch t := t.(type) {
	case *core.DLeaf:
		return bodyUseCount(t.Body, sym)
	case *core.DGuard:
		return atomUseCount(t.Cond, sym) + dtreeUseCount(t.Then, sym) + dtreeUseCount(t.Else, sym)
	case *core.DSwitch:
		n := atomUseCount(t.Subj, sym)
		for _, c := range t.Cases {
			n += bodyUseCount(c.Body, sym)
		}
		if t.Default != nil {
			n += dtreeUseCount(t.Default, sym)
		}
		return n
	case *core.DPanic:
		return atomUseCount(t.Subj, sym)
	default:
		panic("unreachable")
	}
}

func dtreeUses(t core.DTree, sym *resolve.Symbol) bool {
	return dtreeUseCount(t, sym) != 0
}

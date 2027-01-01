package check

import (
	"fmt"
	"path"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/types"
)

// The mutable-sharing lint of spec section 10 — a post-inference
// sweep over the typed declarations, run as the last step of Check.
// It needs solved types (a `Chan.make`'s element is a fresh meta at
// the call site), the checker's type-declaration tables (containment
// expands declared bodies), and shadowedBuiltin (builtin recognition
// is by declaration, not spelling), so it lives inside check even
// though its findings carry Phase "lint" in the code table. The two
// rules — W0701 on `Chan.make` and W0702 on `go { ... }` captures —
// warn rather than error, so they never gate a later phase. See
// docs/decisions/2026-11-04-mutable-sharing-lint.md.

// rtMakeChan identifies the `Chan.make` member on a typed
// application: the compiler-owned member table forwards it to
// rt.MakeChan (internal/stdlib/builtin.go), so the callee symbol
// carries the runtime package path. Aliasing (`let mk = Chan.make`)
// discards that symbol and is intentionally not recognized.
const (
	rtPath        = "github.com/podhmo/gom/rt"
	rtMakeChanSym = "MakeChan"
)

// lintMutableSharing reports W0701 (a channel made with a mutable
// element type) and W0702 (a `go` body capturing a variable whose
// type contains mutable values). Runs unconditionally after
// finalize: warning-only output cannot produce false errors, and
// every type the sweep consults is a post-default solution — an
// unsolved leftover meta is simply not mutable.
func (c *checker) lintMutableSharing() {
	// W0702's capture walk descends into nested `go` bodies, so the
	// same use site is seen once per enclosing boundary. Those
	// reports are byte-identical — same span, same message, same
	// data — so goWarned collapses them to the first.
	goWarned := map[diag.Span]bool{}
	aliases := c.lintAliases()
	methodValues := c.lintMethodValues()
	tempMethodWarned := map[*MemberExpr]bool{}
	for _, d := range c.decls {
		WalkDecl(d, func(e Expr) {
			switch e := e.(type) {
			case *Apply:
				c.lintChanMake(e, aliases)
				c.lintGoSliceCopy(e, aliases)
				c.lintTempReceiverPointerMethod(e, aliases, methodValues, tempMethodWarned)
				c.lintErrorsAsTarget(e, aliases)
			case *GoExpr:
				c.lintGoCaptures(e, goWarned)
			case *Lit, *Var, *MemberExpr, *Hole, *StrInterp, *Lambda,
				*If, *Match, *Block, *Let, *Ignore, *Try, *FieldAssign,
				*For, *SelectExpr, *ListLit, *TupleLit, *Spread,
				*RecordLit, *Ascribe, *Unary, *Binary:
			default:
				panic("unreachable")
			}
		})
	}
}

// lintChanMake warns when a `Chan.make` call's element type contains
// mutable values — the channel carries the value across goroutines,
// so `Chan (Ref Int)` shares mutation by design, not by accident.
// chanElem answers "is this really a builtin channel": under a
// file-local `type Chan` the result type spells the local ADT and the
// shadowed-signature E0415 already covers the site.
//
// lintAliases maps a let-bound symbol to the symbol its value
// denotes, for `let mk = Chan.make`-style aliases. Both top-level
// and expression-level lets are collected so callee-matching lints
// recognize builtin or Go calls made through an alias.
func (c *checker) lintAliases() map[*resolve.Symbol]*resolve.Symbol {
	add := func(aliases map[*resolve.Symbol]*resolve.Symbol, p Pat, v Expr) {
		vp, ok := p.(*VarPat)
		if !ok || vp.Sym == nil {
			return
		}
		var target *resolve.Symbol
		switch v := v.(type) {
		case *Var:
			target = v.Sym
		case *MemberExpr:
			target = v.Sym
		case *Apply, *Ascribe, *Binary, *Block, *FieldAssign, *For,
			*GoExpr, *Hole, *If, *Ignore, *Lambda, *Let, *ListLit,
			*Lit, *Match, *RecordLit, *SelectExpr, *Spread,
			*StrInterp, *Try, *TupleLit, *Unary:
			// Only whole-symbol aliases are tracked.
		default:
			panic("unreachable")
		}
		if target != nil {
			aliases[vp.Sym] = target
		}
	}
	aliases := map[*resolve.Symbol]*resolve.Symbol{}
	for _, d := range c.decls {
		if ld, ok := d.(*LetDecl); ok && ld.Value != nil {
			add(aliases, ld.Pat, ld.Value)
		}
		WalkDecl(d, func(e Expr) {
			if l, ok := e.(*Let); ok {
				add(aliases, l.Pat, l.Value)
			}
		})
	}
	return aliases
}

// lintMethodValues maps a let-bound symbol to the method-value
// selection it binds (`let inc = x.Inc`). Unlike lintAliases, this table
// keeps the receiver expression: chasing the alias to the method symbol
// alone would lose whether the captured receiver was temporary.
func (c *checker) lintMethodValues() map[*resolve.Symbol]*MemberExpr {
	add := func(methodValues map[*resolve.Symbol]*MemberExpr, p Pat, v Expr) {
		vp, ok := p.(*VarPat)
		if !ok || vp.Sym == nil {
			return
		}
		me, ok := v.(*MemberExpr)
		if !ok || me.Sym == nil || me.Sym.Kind != resolve.KindMethod || !me.Sym.IsGo {
			return
		}
		methodValues[vp.Sym] = me
	}
	methodValues := map[*resolve.Symbol]*MemberExpr{}
	for _, d := range c.decls {
		if ld, ok := d.(*LetDecl); ok && ld.Value != nil {
			add(methodValues, ld.Pat, ld.Value)
		}
		WalkDecl(d, func(e Expr) {
			if l, ok := e.(*Let); ok {
				add(methodValues, l.Pat, l.Value)
			}
		})
	}
	return methodValues
}

// lintCallee resolves the static callee of an application, chasing
// let-bound aliases (`let mk = Chan.make`). It returns the eventual
// symbol the call invokes, or nil when it cannot see one. Each let
// binds a fresh symbol, so the chase cannot cycle.
func (c *checker) lintCallee(ap *Apply, aliases map[*resolve.Symbol]*resolve.Symbol) *resolve.Symbol {
	sym := ap.Call.Callee
	if sym == nil {
		switch f := ap.Fn.(type) {
		case *Var:
			sym = f.Sym
		case *MemberExpr:
			sym = f.Sym
		case *Apply, *Ascribe, *Binary, *Block, *FieldAssign, *For,
			*GoExpr, *Hole, *If, *Ignore, *Lambda, *Let, *ListLit,
			*Lit, *Match, *RecordLit, *SelectExpr, *Spread,
			*StrInterp, *Try, *TupleLit, *Unary:
			// No resolvable callee.
		default:
			panic("unreachable")
		}
	}
	for sym != nil {
		next, ok := aliases[sym]
		if !ok {
			break
		}
		sym = next
	}
	return sym
}

// lintChanMake warns when a `Chan.make` call's element type
// contains mutable values (the full contract sits on
// lintMutableSharing). The callee lookup chases value aliases —
// `let mk = Chan.make` invokes the same builtin through a
// CallUnknown use site, which name matching alone would miss.
func (c *checker) lintChanMake(ap *Apply, aliases map[*resolve.Symbol]*resolve.Symbol) {
	callee := c.lintCallee(ap, aliases)
	if callee == nil || callee.Name != rtMakeChanSym ||
		callee.Package != rtPath {
		return
	}
	elem, _, ok := c.chanElem(ap.Type())
	if !ok {
		return
	}
	if !c.containsMutable(elem, map[conKey]bool{}) {
		return
	}
	elem = types.Chase(elem)
	elemS := types.Display(elem, metaNamer())
	c.diags.Add(diag.Warning("W0701",
		fmt.Sprintf("a channel's element type %s contains mutable values", elemS)).
		At(ap.Span()).Set("type", elemS))
}

// lintGoSliceCopy reports W0501 for a Unit-result Go call that
// passes a `List` argument into a `List` (slice) parameter: the
// boundary copies the list into a fresh []T (spec 8.5), so a callee
// whose contract is in-place mutation — sort.Strings is the
// canonical case — has no observable effect on the Gom value. The
// result-shape test is the false-positive control: a read-only
// []T consumer returns a value (strings.Join, sort.SearchStrings),
// so it never trips the rule; the signal.Notify family is the
// documented exception, and the wording stays conditional for it.
// A declared `a` type parameter is not a List — `Ptr.set p xs`
// binds the list itself, no copy — so generic parameter positions
// stay silent. The copy test is over the callee's *declared*
// parameter and the argument's own type after peeling the implicit
// slice Ascribe — and the Ascribe is itself the copy evidence: a
// bare `Go.Slice` reaches its []T slot verbatim (a `..gs` spread
// expands the slice itself, a `...[]T` element shares backing),
// so only an ascribe-materialized `Go.Slice` counts as copied.
func (c *checker) lintGoSliceCopy(ap *Apply, aliases map[*resolve.Symbol]*resolve.Symbol) {
	callee := c.lintCallee(ap, aliases)
	if callee == nil || !callee.IsGo {
		return
	}
	if !c.isBuiltinCon(types.Chase(ap.Type()), "Unit") {
		return
	}
	sig, ok := c.sigOf(callee, ap.Sp)
	if !ok {
		return
	}
	params, _ := flattenFunc(sig.Type)
	if callee.Package == rtPath && callee.Name == "RefSet" {
		// RefSet assigns the copied value into the cell; it does not
		// mutate the slice in place, so the generic Unit-result copy
		// heuristic is noise for this compiler-known runtime helper.
		return
	}
	for i, a := range ap.Args {
		pi := i
		if ap.Call.ArgToParam != nil && i < len(ap.Call.ArgToParam) {
			pi = ap.Call.ArgToParam[i]
		}
		if pi < 0 || pi >= len(params) {
			continue
		}
		if pi < len(callee.NonMutatingSlices) && callee.NonMutatingSlices[pi] {
			// The callee declares that this slice parameter is not
			// mutated in place, so the copied backing cannot carry a
			// mutation result the caller might expect.
			continue
		}
		got := a.Value
		if sp, ok := got.(*Spread); ok {
			got = sp.X
		}
		// The implicit List ↔ Go.Slice boundary conversion wraps
		// the argument in a Slice-marked Ascribe — the copy
		// question is decided by the value underneath, so peel it.
		materialized := false
		if as, ok := got.(*Ascribe); ok && as.Slice {
			got = as.X
			materialized = true
		} else if as, ok := got.(*Ascribe); ok {
			// A `List` → named Go slice chain is a plain outer
			// Ascribe around the Slice-marked boundary copy. Peel
			// both layers so the copy question sees the original
			// List rather than the named collection wrapper.
			if inner, ok := as.X.(*Ascribe); ok && inner.Slice {
				got = inner.X
				materialized = true
			}
		}
		gotT := types.Chase(got.Type())
		want := types.Chase(params[pi].Type)
		// A type parameter spells its use-site instantiation —
		// `s S` under `S ~[]E` surfaces as the `Go.Slice` the
		// argument actually crossed into (spec 8.1.6), so the
		// copy question is decided on that shape, not on `S`.
		if v, isVar := want.(*types.Var); isVar {
			for j, tp := range sig.TypeParams {
				if tp.ID == v.ID && j < len(ap.Call.TypeArgs) {
					want = types.Chase(ap.Call.TypeArgs[j])
					break
				}
			}
		}
		gotList := c.isBuiltinCon(gotT, "List")
		gotSlice := isGoSliceCon(gotT) && materialized
		wantList := c.isBuiltinCon(want, "List")
		wantSlice := isGoSliceCon(want)
		if !wantSlice {
			if raw, ok := c.collectionOfNamed(want); ok {
				wantSlice = isGoSliceCon(types.Chase(raw))
			}
		}
		// An inline `Go.conv xs : Go.Slice T` copies a `List`
		// operand into a fresh slice at the call site — the same
		// miss the implicit boundary conversion warns for, in the
		// Conv-marked spelling. Nested conv ascribes peel to the
		// copied source; a `Go.Slice`-operand conv (the verbatim
		// pun) shares backing and stays silent, and so does the
		// let-bound shape: a variable holding the copy is a live
		// `Go.Slice` value, passed verbatim.
		convCopied := false
		if as, ok := got.(*Ascribe); ok && as.Conv && isGoSliceCon(gotT) {
			src := as.X
			for {
				inner, ok := src.(*Ascribe)
				if !ok || !inner.Conv {
					break
				}
				src = inner.X
			}
			convCopied = c.isBuiltinCon(types.Chase(src.Type()), "List")
		}
		// A `List` argument always crosses the boundary by copy —
		// `.ToSlice()`/boxing — whether it reaches a `List`- or
		// `Go.Slice`-spelled parameter. A `Go.Slice` argument
		// copies only when the checker materialized it into a
		// `List` first (the peeled ascribe); bare `Go.Slice`
		// arguments pass their backing verbatim.
		copied := convCopied && (wantList || wantSlice) ||
			(wantList && (gotList || gotSlice)) || (wantSlice && gotList)
		if !copied {
			continue
		}
		calleeName := callee.Name
		if callee.Package != "" {
			calleeName = path.Base(callee.Package) + "." + calleeName
		}
		argT := types.Display(got.Type(), metaNamer())
		c.diags.Add(diag.Warning("W0501",
			fmt.Sprintf("`%s` returns Unit and receives its `%s` argument as a copied []T — a callee that mutates the slice in place has no effect on the Gom value", calleeName, argT)).
			At(a.Span()).Set("callee", calleeName).Set("argument", argT))
	}
}

// lintTempReceiverPointerMethod reports W0503 for a Unit-result
// pointer-receiver Go method call whose receiver is a temporary value.
// Lowering makes that receiver addressable through a fresh variable, so
// the generated Go compiles; but a method that mutates its receiver
// writes only the temporary copy. The Unit-result shape mirrors W0501:
// when the call returns a value, that value may have been produced after
// observing the mutation, while a Unit mutator can matter only through
// effects outside the discarded receiver.
//
// The direct form is `temporary.M(args)`. The indirect form binds the
// method value first (`let inc = temporary.Inc`) and invokes it through
// whole-symbol aliases; the receiver is captured when the method value is
// formed, so the same temporary-copy warning follows the alias chain. One
// captured method value warns once even when it is called repeatedly.
func (c *checker) lintTempReceiverPointerMethod(ap *Apply, aliases map[*resolve.Symbol]*resolve.Symbol, methodValues map[*resolve.Symbol]*MemberExpr, warned map[*MemberExpr]bool) {
	me, direct := ap.Fn.(*MemberExpr)
	if direct {
		if ap.Call.Kind != CallGo {
			return
		}
	} else {
		me = methodValueCallee(ap, aliases, methodValues)
		if me == nil || warned[me] {
			return
		}
	}
	if me.Sym == nil || me.Sym.Kind != resolve.KindMethod || !me.Sym.IsGo {
		return
	}
	if !c.isBuiltinCon(types.Chase(ap.Type()), "Unit") {
		return
	}
	if c.isBuiltinCon(types.Chase(me.Recv.Type()), "Ptr") {
		// A Ptr receiver already denotes shared pointee state; the
		// discarded-copy problem is specific to pointer methods reached
		// through Go's addressable-value fallback.
		return
	}
	sig, ok := c.sigOf(me.Sym, ap.Sp)
	if !ok || !sig.PointerReceiver || !temporaryReceiver(me.Recv) {
		return
	}
	if !direct {
		warned[me] = true
	}
	methodName := me.Sym.Name
	if gt, ok := types.Chase(me.Recv.Type()).(*types.Go); ok {
		methodName = gt.EmissionRef().Name + "." + methodName
	} else if me.Sym.Package != "" {
		methodName = path.Base(me.Sym.Package) + "." + methodName
	}
	recvT := types.Display(me.Recv.Type(), metaNamer())
	c.diags.Add(diag.Warning("W0503",
		fmt.Sprintf("`%s` returns Unit and its pointer receiver is a temporary `%s` — if the method mutates the receiver, the mutation is discarded", methodName, recvT)).
		At(me.Recv.Span()).Set("method", methodName).Set("receiver", recvT))
}

// methodValueCallee resolves an application through whole-symbol aliases
// to the method-value selection whose receiver it captured. Only Var
// callees need the chase: a MemberExpr callee is the direct selection.
func methodValueCallee(ap *Apply, aliases map[*resolve.Symbol]*resolve.Symbol, methodValues map[*resolve.Symbol]*MemberExpr) *MemberExpr {
	v, ok := ap.Fn.(*Var)
	if !ok || v.Sym == nil {
		return nil
	}
	for sym := v.Sym; sym != nil; {
		if me := methodValues[sym]; me != nil {
			return me
		}
		next, ok := aliases[sym]
		if !ok {
			break
		}
		sym = next
	}
	return nil
}

// temporaryReceiver reports whether a receiver expression denotes a
// fresh value rather than an addressable binding/field chain. Direct
// variables and package-level value members are observable after the
// call. A field selection remains observable only when its own receiver
// is; every other expression form is materialized as the value the call
// consumes. Plain ascription is transparent, while conversions and
// materializations produce the converted value.
func temporaryReceiver(e Expr) bool {
	switch e := e.(type) {
	case *Var:
		return false
	case *MemberExpr:
		if e.Sym != nil && e.Sym.Kind == resolve.KindField {
			return temporaryReceiver(e.Recv)
		}
		return false
	case *Ascribe:
		if !e.Conv && !e.Iface && !e.Slice && !e.ChanDir && !e.TryAs && !e.Mat {
			return temporaryReceiver(e.X)
		}
		return true
	case *Apply, *Lit, *StrInterp, *Unary, *Binary, *Lambda, *If, *Match,
		*Block, *Let, *Ignore, *Try, *FieldAssign, *GoExpr, *For, *SelectExpr,
		*ListLit, *TupleLit, *RecordLit, *Hole, *Spread:
		return true
	default:
		panic("unreachable")
	}
}

// isGoSliceCon reports whether the chased type is `Go.Slice _`.
func isGoSliceCon(t types.Type) bool {
	con, ok := t.(*types.Con)
	return ok && con.Qual == "Go" && con.Name == "Slice"
}

// lintErrorsAsTarget reports W0502 when an `errors.As` call's
// target argument provably violates the contract Go's types do
// not express: the target must be a non-nil pointer whose element
// type implements error or is an interface — anything else panics
// at run time. `errors.As` derives `(GoError, Go.Any) -> Bool` and
// `Go.Any` accepts every argument, so the trap typechecks today.
// The lint fires only on statically provable violations — a
// non-`Ptr` argument, a literal `Ptr.nil`, or a `Ptr E` over a
// concrete shape that is neither an interface nor able to
// implement error — and stays silent where it cannot disprove the
// call cheaply: named Go types (types.Go — `Ptr <Go error type>`
// is the intended spelling), `GoError`/`Go.Any` elements, and
// unsolved metas (docs/decisions/
// 2026-11-05-errors-as-target-lint.md). `Ptr (Ptr E)` warns when
// E is provably not a named, non-interface type — `*E` is then a
// guaranteed panic (docs/decisions/
// 2026-11-19-errors-as-nested-ptr-lint.md).
func (c *checker) lintErrorsAsTarget(ap *Apply, aliases map[*resolve.Symbol]*resolve.Symbol) {
	callee := c.lintCallee(ap, aliases)
	if callee == nil || !callee.IsGo ||
		callee.Name != "As" || callee.Package != "errors" {
		return
	}
	for i, a := range ap.Args {
		pi := i
		if ap.Call.ArgToParam != nil && i < len(ap.Call.ArgToParam) {
			pi = ap.Call.ArgToParam[i]
		}
		if pi != 1 { // target is parameter 1 — the error parameter needs no check
			continue
		}
		got := a.Value
		for {
			as, ok := got.(*Ascribe)
			if !ok {
				break
			}
			got = as.X
		}
		// A literal `Ptr.nil` target panics on the non-nil half of
		// the contract — recognition goes through the rt-backed
		// callee symbol like every builtin.
		if inner, ok := got.(*Apply); ok && inner.Call.Callee != nil {
			callee := inner.Call.Callee
			spelling := ""
			switch {
			case callee.Package == rtPath && callee.Name == "PtrNil":
				spelling = "Ptr.nil"
			case callee.Package == "Go" && callee.Name == "nil":
				spelling = "Go.nil"
			}
			if spelling != "" {
				c.diags.Add(diag.Warning("W0502",
					"`errors.As` requires a non-nil pointer target — `"+spelling+"` panics at run time").
					At(a.Span()).Set("argument", spelling))
				return
			}
		}
		gotT := types.Chase(got.Type())
		con, ok := gotT.(*types.Con)
		if !ok || con.Qual != "" || con.Name != "Ptr" || len(con.Args) != 1 ||
			c.shadowedBuiltin("Ptr") {
			// Not `Ptr` — warn only when the argument is
			// *provably* not a pointer. `types.Go` may hide a
			// named pointer type, `Go.Any` may hold one, and a
			// meta/var may still resolve to `Ptr` — all stay
			// silent, same as the element-side arm.
			if c.provablyNotPtrTarget(gotT, map[conKey]bool{}) {
				gotS := types.Display(gotT, metaNamer())
				c.diags.Add(diag.Warning("W0502",
					fmt.Sprintf("`errors.As` requires a non-nil pointer target — an argument of type %s panics at run time", gotS)).
					At(a.Span()).Set("argument", gotS))
			}
			return
		}
		if bad := c.notAsTargetElem(types.Chase(con.Args[0]), map[conKey]bool{}); bad {
			elem := types.Chase(con.Args[0])
			elemS := types.Display(elem, metaNamer())
			c.diags.Add(diag.Warning("W0502",
				fmt.Sprintf("`errors.As` requires the target's element type to implement error or be an interface — %s is neither and panics at run time", elemS)).
				At(a.Span()).Set("argument", elemS))
		}
		return
	}
}

// notAsTargetElem reports whether a `Ptr` element type is provably
// a concrete shape that can neither implement error nor be an
// interface — the shapes `errors.As` rejects outright. The
// judgment is representation-level: emitted Go structs, scalars,
// slices, maps, channels and function types carry no methods, so
// `*T` over them is a guaranteed panic. `Option` and declared sums
// stay silent — their Go representations are interfaces, a legal
// target element — and so does anything the checker cannot place
// (named Go types, `GoError`, `Go.Any`, metas). `Ptr` warns when
// its own element is provably unusable (`Ptr (Ptr E)` —
// ptrElemProvablyInvalid). Aliases resolve to their body; the
// seen map guards cycles the same way containsMutable does.
func (c *checker) notAsTargetElem(t types.Type, seen map[conKey]bool) bool {
	switch t := t.(type) {
	case *types.Meta, *types.Var, *types.Go:
		return false
	case *types.Func, *types.Tuple:
		return true
	case *types.Con:
		switch t.Qual {
		case "Go":
			// `Go.Any` — spelled `any` — is an interface, a legal
			// target element; Slice/Map are concrete.
			return t.Name == "Slice" || t.Name == "Map"
		case "":
			switch t.Name {
			case "Unit", "Bool", "Int", "Int32", "Int64", "Uint", "Uint64", "Float", "Float32",
				"Char", "Byte", "String", "List", "Ref", "Array",
				"Chan", "RecvChan", "SendChan", "Task", "Result":
				if !c.shadowedBuiltin(t.Name) {
					return true
				}
			case "GoError", "Option":
				// `*error` and `*Option`/`Option`-shaped
				// interfaces are legal targets.
				if !c.shadowedBuiltin(t.Name) {
					return false
				}
			case "Ptr":
				// `Ptr (Ptr E)` makes the target `**E` —
				// `*E` satisfies the contract only when E
				// is a named, non-interface type, so an
				// unnamed or interface-typed E is a
				// provable panic (ptrElemProvablyInvalid).
				if len(t.Args) == 1 && !c.shadowedBuiltin(t.Name) {
					return c.ptrElemProvablyInvalid(types.Chase(t.Args[0]), seen)
				}
				return false
			}
		}
		// Declared names (file-local and imported alike) classify
		// by declaration kind.
		key := conKey{qual: t.Qual, name: t.Name}
		ti := c.tyCons[key]
		if ti == nil || seen[key] {
			return false
		}
		seen[key] = true
		switch ti.kind {
		case kindAlias:
			sub := types.Subst{}
			for i, v := range ti.params {
				if i < len(t.Args) {
					sub[v.ID] = t.Args[i]
				}
			}
			return c.notAsTargetElem(types.Chase(sub.Apply(ti.alias)), seen)
		case kindRecord:
			// A declared record emits a Go struct — `*T`
			// over it can never satisfy the contract.
			return true
		case kindSum, kindAbstract:
			// Sums emit sealed interfaces — a legal target
			// element — and an abstract declaration hides a
			// representation the checker cannot place.
			return false
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

// ptrElemProvablyInvalid reports whether E in `Ptr (Ptr E)` —
// the pointed-to type `*E` handed to `errors.As` — provably
// cannot satisfy the target contract. `*E` is itself never an
// interface type, and its method set is declared on E, so it
// can implement error only when E is a named, non-interface
// type. E's representation being unnamed (scalars, slices,
// maps, function and composite literals, `Ptr` itself) or an
// interface (sums, `Option`, `GoError`, `Go.Any`) is a
// guaranteed panic. Silence is kept for everything that might
// be a named non-interface type: `types.Go`, unsolved
// metas/rigid vars, declared records (`*R`'s Error() cannot be
// disproved) and abstract declarations. Aliases resolve to
// their body; the seen map is shared with the caller's walk.
func (c *checker) ptrElemProvablyInvalid(t types.Type, seen map[conKey]bool) bool {
	switch t := t.(type) {
	case *types.Meta, *types.Var, *types.Go:
		return false
	case *types.Func, *types.Tuple:
		return true
	case *types.Con:
		switch t.Qual {
		case "Go":
			// `Go.Slice`/`Go.Map` emit unnamed composite
			// types and `Go.Any` is an interface — `*T`
			// over any of them has no method set.
			return true
		case "":
			if _, ok := builtinTypeArity[t.Name]; ok &&
				!c.shadowedBuiltin(t.Name) {
				// Every builtin's representation is
				// unnamed or an interface — scalars and
				// composites the former; GoError, Option
				// and `Ptr` itself the latter or unnamed
				// at every depth.
				return true
			}
		}
		key := conKey{qual: t.Qual, name: t.Name}
		ti := c.tyCons[key]
		if ti == nil || seen[key] {
			return false
		}
		seen[key] = true
		switch ti.kind {
		case kindAlias:
			sub := types.Subst{}
			for i, v := range ti.params {
				if i < len(t.Args) {
					sub[v.ID] = t.Args[i]
				}
			}
			return c.ptrElemProvablyInvalid(types.Chase(sub.Apply(ti.alias)), seen)
		case kindSum:
			// A declared sum emits a sealed interface —
			// `*I` has no method set and is not an
			// interface.
			return true
		case kindRecord, kindAbstract:
			// `*R` over a named struct may carry an
			// Error method the checker cannot see, and
			// an abstract declaration may hide a named
			// representation — both stay silent.
			return false
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

// provablyNotPtrTarget reports whether t is provably *not* a
// pointer type — the shapes `errors.As` rejects in the target
// position. It is the non-`Ptr` arm's mirror of
// `notAsTargetElem`'s conservatism: `types.Go` may hide a named
// pointer type, `Go.Any` may hold one, a meta or rigid var may
// still resolve to `Ptr`, and abstract declarations hide their
// representation — all stay silent. Declared sums warn here where
// the element arm stays silent: a sealed-interface *value* is a
// legal target element through `Ptr` but is never itself a
// pointer.
func (c *checker) provablyNotPtrTarget(t types.Type, seen map[conKey]bool) bool {
	switch t := t.(type) {
	case *types.Meta, *types.Var, *types.Go:
		return false
	case *types.Func, *types.Tuple:
		return true
	case *types.Con:
		switch t.Qual {
		case "Go":
			// `Go.Any` may hold a pointer at run time; Slice and
			// Map are provably not pointers.
			return t.Name == "Slice" || t.Name == "Map"
		case "":
			if _, ok := builtinTypeArity[t.Name]; ok &&
				t.Name != "Ptr" && !c.shadowedBuiltin(t.Name) {
				return true
			}
		}
		key := conKey{qual: t.Qual, name: t.Name}
		ti := c.tyCons[key]
		if ti == nil || seen[key] {
			return false
		}
		seen[key] = true
		switch ti.kind {
		case kindAlias:
			sub := types.Subst{}
			for i, v := range ti.params {
				if i < len(t.Args) {
					sub[v.ID] = t.Args[i]
				}
			}
			return c.provablyNotPtrTarget(types.Chase(sub.Apply(ti.alias)), seen)
		case kindRecord, kindSum:
			// A struct value or a sealed-interface value is
			// provably not a pointer.
			return true
		case kindAbstract:
			return false
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

// lintGoCaptures warns once per variable a `go` body closes over
// whose type contains mutable values. A variable is captured when a
// value-level Var or member selection inside the body names a symbol
// whose binder lies outside the body's span — Def positions make the
// test purely lexical, so lets, lambda parameters and match binders
// introduced inside the body never count. Nested `go` blocks warn
// independently: each goroutine boundary is a separate sharing
// event. When the same use site is reachable through several
// boundaries — `go { go { r } }` — the events produce identical
// warnings, so reported (shared across the sweep) keeps only the
// first; a use inside exactly one boundary still warns once.
func (c *checker) lintGoCaptures(g *GoExpr, reported map[diag.Span]bool) {
	if g.Body == nil {
		return
	}
	bsp := g.Body.Span()
	seen := map[*resolve.Symbol]bool{}
	WalkExpr(g.Body, func(e Expr) {
		var sym *resolve.Symbol
		var t types.Type
		var sp diag.Span
		switch e := e.(type) {
		case *Var:
			sym, t, sp = e.Sym, e.Type(), e.Sp
		case *MemberExpr:
			sym, t, sp = e.Sym, e.Type(), e.Sp
		case *Lit, *Apply, *Hole, *StrInterp, *Lambda, *If, *Match,
			*Block, *Let, *Ignore, *Try, *FieldAssign, *GoExpr, *For,
			*SelectExpr, *ListLit, *TupleLit, *Spread, *RecordLit,
			*Ascribe, *Unary, *Binary:
			return
		default:
			panic("unreachable")
		}
		if sym == nil || seen[sym] {
			return
		}
		// KindVar covers lets, parameters and pattern variables — the
		// bindings a `go` body can share. A generalized value-let
		// flips to KindFunc for emission but still denotes a value:
		// thunks counts it, and so does a polymorphic `let`
		// signature loaded through a .gomi member table (sym.Thunk).
		// Functions, constructors, fields, methods and modules are
		// not capturable state.
		if sym.Kind != resolve.KindVar && !c.thunks[sym] && !sym.Thunk {
			return
		}
		if def := sym.DefSpan(); def.File == bsp.File &&
			def.Start >= bsp.Start && def.End <= bsp.End {
			return // bound inside the body — not a capture
		}
		seen[sym] = true
		if !c.containsMutable(t, map[conKey]bool{}) {
			return
		}
		if reported[sp] {
			// An enclosing boundary already warned at this use
			// site — the duplicate would carry no distinct
			// information (span, message and data are the
			// same). Distinct sites still warn apart.
			return
		}
		reported[sp] = true
		t = types.Chase(t)
		tS := types.Display(t, metaNamer())
		c.diags.Add(diag.Warning("W0702",
			fmt.Sprintf("`go {}` captures `%s` whose type %s contains mutable values", sym.Name, tS)).
			At(sp).Set("name", sym.Name).Set("type", tS))
	})
}

// sharedGoTypes names the Go package types whose values are built
// for concurrent sharing — the `sync` package's guard types,
// `sync/atomic`'s word types and `errgroup.Group`. A `Ptr` to one is
// exempt from W0701/W0702: the pointee's own synchronization covers
// the sharing, and handing the pointer across goroutines is the
// type's contract rather than an accident (the rgrep/errgroup
// probes hit this as noise). The list is closed like the lint's
// other builtin tables — a type joins only when its own
// documentation promises safe concurrent use.
var sharedGoTypes = map[types.NamedRef]bool{
	{Path: "sync", Name: "WaitGroup"}:                   true,
	{Path: "sync", Name: "Mutex"}:                       true,
	{Path: "sync", Name: "RWMutex"}:                     true,
	{Path: "sync", Name: "Map"}:                         true,
	{Path: "sync", Name: "Once"}:                        true,
	{Path: "sync", Name: "Pool"}:                        true,
	{Path: "sync", Name: "Cond"}:                        true,
	{Path: "sync/atomic", Name: "Bool"}:                 true,
	{Path: "sync/atomic", Name: "Int32"}:                true,
	{Path: "sync/atomic", Name: "Int64"}:                true,
	{Path: "sync/atomic", Name: "Uint32"}:               true,
	{Path: "sync/atomic", Name: "Uint64"}:               true,
	{Path: "sync/atomic", Name: "Uintptr"}:              true,
	{Path: "sync/atomic", Name: "Value"}:                true,
	{Path: "sync/atomic", Name: "Pointer"}:              true,
	{Path: "golang.org/x/sync/errgroup", Name: "Group"}: true,
}

// sharedGoTypePtr reports whether the `Ptr` con wraps an
// internally-synchronized named Go type — the exempt shape.
func sharedGoTypePtr(t *types.Con) bool {
	if len(t.Args) != 1 {
		return false
	}
	g, ok := types.Chase(t.Args[0]).(*types.Go)
	return ok && sharedGoTypes[g.Ref]
}

// containsMutable reports whether a value of type t can reach the
// mutable constructors of spec section 10 — `Ref a`, `Array a`,
// `Ptr T`, `Go.Slice a`, `Go.Map k v` — either directly or through
// type arguments, tuple elements, or the fields and payloads of a
// declared type body (substituted with the use's own arguments). The
// judgment is lexical like every builtin recognition: under a
// file-local `type Ref` the unqualified name denotes the local ADT,
// which is expanded like any declaration instead of auto-flagging.
//
// Function types are opaque to the walk — a function value is itself
// immutable, and what a closure shares is not visible in its type —
// and so are opaque Go named types (`sync.Mutex` cannot be
// inspected). seen guards declared-body expansion so recursive
// declarations terminate.
func (c *checker) containsMutable(t types.Type, seen map[conKey]bool) bool {
	switch t := types.Chase(t).(type) {
	case *types.Meta, *types.Var:
		// An undetermined or abstract type carries no decided
		// mutable constructor — the concrete use sites that pin it
		// warn there instead.
		return false
	case *types.Func:
		return false
	case *types.Tuple:
		for _, e := range t.Elems {
			if c.containsMutable(e, seen) {
				return true
			}
		}
		return false
	case *types.Go:
		for _, a := range t.Args {
			if c.containsMutable(a, seen) {
				return true
			}
		}
		return false
	case *types.Con:
		switch {
		case t.Qual == "Go":
			if t.Name == "Slice" || t.Name == "Map" {
				return true
			}
		case t.Qual == "":
			switch t.Name {
			case "Ref", "Array":
				if !c.shadowedBuiltin(t.Name) {
					return true
				}
			case "Ptr":
				if !c.shadowedBuiltin(t.Name) && !sharedGoTypePtr(t) {
					return true
				}
			}
		}
		for _, a := range t.Args {
			if c.containsMutable(a, seen) {
				return true
			}
		}
		key := conKey{qual: t.Qual, name: t.Name}
		ti := c.tyCons[key]
		if ti == nil || seen[key] {
			return false
		}
		if ti.mutable {
			// `//gom:mutable` on the interface declaration —
			// the type's body is invisible here, so the
			// directive carries the judgment.
			return true
		}
		seen[key] = true
		sub := types.Subst{}
		for i, v := range ti.params {
			if i < len(t.Args) {
				sub[v.ID] = t.Args[i]
			}
		}
		switch ti.kind {
		case kindAbstract:
			return false
		case kindAlias:
			return c.containsMutable(sub.Apply(ti.alias), seen)
		case kindRecord:
			for _, f := range ti.fields {
				if c.containsMutable(sub.Apply(f.typ), seen) {
					return true
				}
			}
			return false
		case kindSum:
			for _, v := range ti.variants {
				for _, f := range v.fields {
					if c.containsMutable(sub.Apply(f.typ), seen) {
						return true
					}
				}
			}
			return false
		default:
			panic("unreachable")
		}
	default:
		panic("unreachable")
	}
}

// lintDiscardedFunc reports W0901 on each surface that drops a value
// whose type settles to *types.Func — `ignore e`, wildcard
// left-hand sides (`let _ = e`, including package-level `*LetDecl`
// patterns), and `_` slots anywhere inside a match arm's pattern.
// A dropped partial application loses the remaining call silently
// (docs/decisions/2026-11-24-partial-application-lint.md). Like the
// mutable-sharing sweep it runs post-inference and warning-only, so
// it never gates a later phase.
func (c *checker) lintDiscardedFunc() {
	for _, d := range c.decls {
		if ld, ok := d.(*LetDecl); ok {
			// WalkDecl visits the initializer but not the binding
			// pattern — top-level wildcard slots need a direct look.
			c.lintDiscardPat(ld.Pat)
		}
		WalkDecl(d, func(e Expr) {
			switch e := e.(type) {
			case *Ignore:
				if isFuncType(e.X.Type()) {
					c.warnDiscardFunc(e.X.Span())
				}
			case *Let:
				c.lintDiscardPat(e.Pat)
			case *Match:
				for _, a := range e.Arms {
					c.lintDiscardPat(a.Pat)
				}
			case *Apply, *Ascribe, *Binary, *Block, *FieldAssign, *For,
				*GoExpr, *Hole, *If, *Lambda, *ListLit, *Lit,
				*MemberExpr, *RecordLit, *SelectExpr, *Spread,
				*StrInterp, *Try, *TupleLit, *Unary, *Var:
			default:
				panic("unreachable")
			}
		})
	}
}

// lintDiscardPat warns on every `_` slot inside p whose discarded
// slot type is a function.
func (c *checker) lintDiscardPat(p Pat) {
	walkWildPats(p, func(wp *WildPat) {
		if isFuncType(wp.Type()) {
			c.warnDiscardFunc(wp.Span())
		}
	})
}

func (c *checker) warnDiscardFunc(sp diag.Span) {
	c.diags.Add(diag.Warning("W0901",
		"a function value is discarded — any unapplied rest of a call is lost").At(sp))
}

// walkWildPats calls fn on every `_` inside p, descending through
// nested patterns.
func walkWildPats(p Pat, fn func(*WildPat)) {
	switch p := p.(type) {
	case *WildPat:
		fn(p)
	case *VarPat, *LitPat, *TypePat:
	case *CtorPat:
		for _, a := range p.Args {
			walkWildPats(a.Pat, fn)
		}
		for _, f := range p.Fields {
			walkWildPats(f.Pat, fn)
		}
	case *TuplePat:
		for _, e := range p.Elems {
			walkWildPats(e, fn)
		}
	case *RecordPat:
		for _, f := range p.Fields {
			walkWildPats(f.Pat, fn)
		}
	case *ListPat:
		for _, e := range p.Elems {
			walkWildPats(e, fn)
		}
		if p.Rest != nil {
			walkWildPats(p.Rest, fn)
		}
	case *OrPat:
		for _, a := range p.Alts {
			walkWildPats(a, fn)
		}
	case *AsPat:
		// `p as name` retains the whole value through the `as`
		// binding — nothing under it is discarded, `_ as f`
		// included.
	default:
		panic("unreachable")
	}
}

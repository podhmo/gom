package check

// @method — a Gom record type can declare the Go methods it
// implements (docs/decisions/2026-11-21-go-iface-impl.md). The
// declaration's first parameter is the receiver; codegen emits the
// ordinary function plus a forwarding Go method. checkMethodDecl
// validates the declaration shape and records the method on the
// receiver's constructor; implementsIface is the conformance test a
// Go interface boundary applies.

import (
	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
)

// GomMethod is one declared Go method of a Gom type — recorded per
// receiver for conformance checks and .gomi round-trips.
type GomMethod struct {
	Name    string      // Go method name — core.ExportName of the fn's name
	Sig     *types.Func // the signature without the receiver
	PtrRecv bool        // declared on `Ptr T` — only `*T` carries it in Go
	// Emitted marks a method whose Sig already uses the concrete Go
	// method spelling (the hand-written builtin representations).
	// Ordinary @method declarations leave it false: their Gom-facing
	// signature still needs the method-boundary spelling (`Int`→`int`,
	// root `List`→slice) before it can compare with a Go interface.
	Emitted bool
}

// InterfaceMethod is one method a Go interface requires.
type InterfaceMethod struct {
	Name string
	Sig  *types.Func
	// GoSig is the method's raw Go signature the way reflect spells
	// a bound method — `func(int64) string`. Unlike Sig it is not
	// gom-adapted (a `-> Result` method stays `func() error`), which
	// is the form eval's implements check compares against. "" when
	// the source cannot render it.
	GoSig string
	// RawParams/RawResults are the method's parameter and result
	// types in the raw Go view — `int` reads `Go.Int` where the
	// gom-view Sig folds it to `Int` — so the conformance check can
	// tell `int` and `int64` positions apart (the gom view cannot).
	// Nil when the source does not track the raw view; the check
	// then falls back to the gom-view comparison.
	RawParams  []types.Type
	RawResults []types.Type
}

// checkMethodDecl validates an @method fn declaration and records
// its method under the receiver's constructor. v1 admits value or
// pointer receivers to an own-package, non-generic record type and
// non-Result returns (E0420 on violation).
func (c *checker) checkMethodDecl(d *syntax.FnDecl, sym *resolve.Symbol, sig *types.Func) {
	fail := func(msg string) {
		c.diags.Add(diag.Error("E0420", msg).At(d.Sp))
	}
	if d.Extern {
		fail("the \"@method\" attribute cannot combine with \"@extern\"")
		return
	}
	if len(d.Params) == 0 || sig == nil || len(sig.Params) == 0 {
		fail("an \"@method\" declaration requires a receiver parameter")
		return
	}
	ptrRecv := false
	base := types.Chase(sig.Params[0].Type)
	if p, ok := base.(*types.Con); ok && p.Qual == "" && p.Name == "Ptr" && len(p.Args) == 1 {
		ptrRecv = true
		base = types.Chase(p.Args[0])
	}
	rc, ok := base.(*types.Con)
	if !ok || rc.Qual != "" {
		fail("an \"@method\" receiver must be a record type declared in this package")
		return
	}
	ti, ok := c.tyCons[conKey{qual: "", name: rc.Name}]
	if !ok || ti.kind != kindRecord {
		fail("an \"@method\" receiver must be a record type declared in this package")
		return
	}
	if len(ti.params) > 0 {
		fail("an \"@method\" receiver cannot be a generic record type: Go methods cannot take type parameters")
		return
	}
	if len(ti.fields) == 1 {
		if _, isVar := types.Chase(ti.fields[0].typ).(*types.Var); !isVar &&
			c.emittedInterfaceType(c.definedUnderlying(rc)) {
			fail("an \"@method\" receiver cannot be a one-field record whose emitted underlying type is an interface")
			return
		}
	}
	if rt, ok := types.Chase(sig.Ret).(*types.Con); ok && rt.Qual == "" && rt.Name == "Result" {
		// `Result T GoError` emits `(T, error)` — the method unwraps
		// via result.ToGo. Any other Err payload has no interface
		// counterpart and stays rejected.
		okRes := len(rt.Args) == 2 && types.Equal(types.Chase(rt.Args[1]), types.GoError)
		if !okRes {
			fail("an \"@method\" function cannot return Result with a non-GoError payload: the (T, error) pair has no interface counterpart")
			return
		}
	}
	if c.methods == nil {
		c.methods = map[conKey][]GomMethod{}
	}
	// Unit parameters carry no Go meaning — drop them like the
	// emitted method wrapper does.
	var ps []types.FuncParam
	for _, fp := range sig.Params[1:] {
		if types.Equal(fp.Type, types.Unit) {
			continue
		}
		ps = append(ps, fp)
	}
	key := conKey{qual: "", name: rc.Name}
	mname := d.MethodName
	if mname == "" {
		mname = core.ExportName(sym.Name)
	}
	c.methods[key] = append(c.methods[key], GomMethod{
		Name:    mname,
		Sig:     types.Fn(sig.Ret, ps...),
		PtrRecv: ptrRecv,
	})
}

// emittedInterfaceType reports whether t's emitted Go representation
// is an interface. Gom sum types are interfaces in the generated
// package; `GoError`, `Go.Any`, and named Go interfaces need the
// boundary oracle. One-field records should be peeled with
// definedUnderlying before calling — their own defined type is not an
// interface even when their field is.
func (c *checker) emittedInterfaceType(t types.Type) bool {
	switch t := types.Chase(t).(type) {
	case *types.Con:
		if (t.Qual == "" && t.Name == "GoError" && !c.shadowedBuiltin("GoError")) ||
			(t.Qual == "Go" && t.Name == "Any") {
			return true
		}
		// Builtin Result is sum-shaped in the language but emits as
		// result.Result[T, E], a struct. Builtin Option and user sum
		// types use the sealed-interface representation.
		if t.Qual == "" && t.Name == "Result" && !c.shadowedBuiltin("Result") {
			return false
		}
		if ti, ok := c.tyCons[conKey{qual: t.Qual, name: t.Name}]; ok && ti.kind == kindSum {
			return true
		}
	case *types.Go:
		if src, ok := c.src.(InterfaceKindSource); ok {
			return src.GoInterface(t)
		}
	case *types.Func, *types.Meta, *types.Tuple, *types.Var:
		return false
	default:
		panic("unreachable")
	}
	return false
}

// implementsIface reports whether the Gom type got conforms to the
// Go interface want — every required method is present in got's
// declared @method set with an equal signature (receiver stripped;
// types.Equal compares the flattened curried forms).
func (c *checker) implementsIface(want, got types.Type) bool {
	if isGoAny(types.Chase(want)) {
		return false
	}
	src, ok := c.src.(InterfaceMethodSource)
	if !ok {
		return false
	}
	need, ok := src.InterfaceMethods(want)
	if !ok || len(need) == 0 {
		return false
	}
	have, concrete := c.gomMethodSetOf(got)
	if !concrete || len(have) == 0 {
		return false
	}
	// Go's method-set rule: `*T` carries value and pointer methods,
	// a bare `T` only value-receiver ones.
	ptrGot := false
	if p, ok := types.Chase(got).(*types.Con); ok && p.Qual == "" && p.Name == "Ptr" && len(p.Args) == 1 {
		ptrGot = true
	}
	set := map[string]GomMethod{}
	for _, m := range have {
		if m.PtrRecv && !ptrGot {
			continue
		}
		set[m.Name] = m
	}
	for _, n := range need {
		m, ok := set[n.Name]
		if !ok || !c.methodSigMatch(m.Sig, n, m.Emitted) {
			return false
		}
	}
	return true
}

// methodSigMatch reports whether the declared method signature s
// satisfies the interface's requirement n. The gom views compare
// with the int/uint families (`Int`/`Int64`, `Uint`/`Uint64`) treated as interchangeable —
// the view folds both Go `int` and `int64` to `Int`, so neither can
// be told apart there — and the width question is answered against
// the raw view instead: a raw `int` position (`Go.Int`) wants the
// type the boundary spells `int` (gom `Int`), a raw `int64`
// position wants the type spelled `int64` (gom `Int64`). Without
// the width pass both directions broke: the all-`Int` spelling
// passed but emitted a signature no interface carries, and the
// correct `Int64`/`Int` spelling failed the folded comparison
// (decisions/2026-11-25-method-iface-width-exact).
func (c *checker) methodSigMatch(s *types.Func, n InterfaceMethod, emitted bool) bool {
	if n.RawParams != nil || n.RawResults != nil {
		return c.methodRawSigMatch(s, n, emitted)
	}
	if !c.methodViewEqual(s, n.Sig) {
		return false
	}
	if n.RawParams == nil && n.RawResults == nil {
		// A source without the raw view cannot tell widths apart;
		// fall back to the exact gom-view comparison the check
		// used before the width pass (the relaxed comparison
		// would admit spellings whose emit the source cannot
		// vouch for).
		return types.Equal(s, n.Sig)
	}
	sp := s.Params
	if len(n.RawParams) != len(sp) {
		return false
	}
	for i, rp := range n.RawParams {
		if !c.methodWidthOk(sp[i].Type, rp, true) {
			return false
		}
	}
	// Correlate the folded result structure with the raw results:
	// a `Result T GoError` payload is raw result 0, a Tuple's
	// elements are the results in order, a plain ret is result 0.
	ret := types.Chase(s.Ret)
	if len(n.RawResults) == 0 {
		return true
	}
	if rc, ok := ret.(*types.Con); ok && rc.Qual == "" && rc.Name == "Result" && len(rc.Args) == 2 {
		payload := types.Chase(rc.Args[0])
		// A Tuple payload spreads over the leading results like a
		// plain tuple return — `(T, error)` carries the Option-
		// unwrapped element widths positionally.
		if tp, ok := payload.(*types.Tuple); ok {
			return c.methodWidthResults(tp.Elems, n.RawResults)
		}
		if len(n.RawResults) > 0 && !c.methodWidthOk(payload, n.RawResults[0], true) {
			return false
		}
		return true
	}
	if tp, ok := ret.(*types.Tuple); ok {
		return c.methodWidthResults(tp.Elems, n.RawResults)
	}
	if types.Equal(ret, types.Unit) {
		return true
	}
	return c.methodWidthOk(ret, n.RawResults[0], true)
}

// methodRawSigMatch compares the method the compiler will emit with
// the interface's raw signature. The comparison happens after the
// method-boundary spelling is applied, so the Gom views `List Int`
// and `Go.Slice Int` (both `[]int64` at a parameter/result root) are
// the same method type while root `Int` (`int`) and `Int64` (`int64`)
// stay distinct.
func (c *checker) methodRawSigMatch(s *types.Func, n InterfaceMethod, emitted bool) bool {
	if len(s.Params) != len(n.RawParams) {
		return false
	}
	for i, p := range s.Params {
		if emitted {
			if !c.methodRawTypeEqual(c.methodEmittedType(p.Type), n.RawParams[i]) {
				return false
			}
		} else if !c.methodBoundaryTypeMatch(p.Type, n.RawParams[i], true) {
			return false
		}
	}
	if emitted {
		raws := c.methodEmittedResults(s.Ret)
		if len(raws) != len(n.RawResults) {
			return false
		}
		for i := range raws {
			if !c.methodRawTypeEqual(raws[i], n.RawResults[i]) {
				return false
			}
		}
		return true
	}
	return c.methodBoundaryResultsMatch(s.Ret, n.RawResults)
}

// methodBoundaryTypeMatch reports whether the declared Gom type u
// emits exactly the raw type r at a method boundary position. Unlike
// comparison after rendering both sides to types.Type, this keeps the
// provenance of shadowed builtin names: a file-local `type Int` never
// becomes the raw int64 leaf merely because its constructor prints as
// `Int`.
func (c *checker) methodBoundaryTypeMatch(u, r types.Type, root bool) bool {
	u, r = types.Chase(u), types.Chase(r)
	if uc, ok := u.(*types.Con); ok && uc.Qual == "" {
		if c.shadowedBuiltin(uc.Name) {
			return false
		}
		if root {
			if uc.Name == "List" && len(uc.Args) == 1 {
				rc, ok := r.(*types.Con)
				return ok && rc.Qual == "Go" && rc.Name == "Slice" && len(rc.Args) == 1 &&
					c.methodBoundaryTypeMatch(uc.Args[0], rc.Args[0], false)
			}
			if uc.Name == "Int" {
				rc, ok := r.(*types.Con)
				return ok && rc.Qual == "Go" && rc.Name == "Int"
			}
			if uc.Name == "Uint" {
				rc, ok := r.(*types.Con)
				return ok && rc.Qual == "Go" && rc.Name == "Uint"
			}
		}
		// Inside a container both int spellings emit int64; the raw
		// view spells that type as builtin Int. A raw int leaf cannot
		// be emitted inside a container at all.
		if uc.Name == "Int" || uc.Name == "Int64" {
			return types.Equal(r, types.Int)
		}
		if uc.Name == "Uint" || uc.Name == "Uint64" {
			return types.Equal(r, types.Uint)
		}
	}
	switch ut := u.(type) {
	case *types.Con:
		rt, ok := r.(*types.Con)
		if !ok || ut.Qual != rt.Qual || ut.Name != rt.Name || len(ut.Args) != len(rt.Args) {
			return false
		}
		for i := range ut.Args {
			if !c.methodBoundaryTypeMatch(ut.Args[i], rt.Args[i], false) {
				return false
			}
		}
		return true
	case *types.Go:
		rt, ok := r.(*types.Go)
		if !ok || ut.Ref != rt.Ref || len(ut.Args) != len(rt.Args) {
			return false
		}
		for i := range ut.Args {
			if !c.methodBoundaryTypeMatch(ut.Args[i], rt.Args[i], false) {
				return false
			}
		}
		return true
	case *types.Tuple:
		rt, ok := r.(*types.Tuple)
		if !ok || len(ut.Elems) != len(rt.Elems) {
			return false
		}
		for i := range ut.Elems {
			if !c.methodBoundaryTypeMatch(ut.Elems[i], rt.Elems[i], false) {
				return false
			}
		}
		return true
	case *types.Func:
		rt, ok := r.(*types.Func)
		if !ok || len(ut.Params) != len(rt.Params) {
			return false
		}
		for i := range ut.Params {
			if !c.methodBoundaryTypeMatch(ut.Params[i].Type, rt.Params[i].Type, false) {
				return false
			}
		}
		return c.methodBoundaryTypeMatch(ut.Ret, rt.Ret, false)
	case *types.Meta, *types.Var:
		return types.Equal(u, r)
	default:
		panic("unreachable")
	}
}

// methodBoundaryResultsMatch is methodBoundaryTypeMatch over the raw
// result list, applying the same Result/tuple spreading codegen uses
// for method wrappers.
func (c *checker) methodBoundaryResultsMatch(ret types.Type, raws []types.Type) bool {
	ret = types.Chase(ret)
	payload := ret
	resErr := false
	if rc, ok := ret.(*types.Con); ok && rc.Qual == "" && rc.Name == "Result" && len(rc.Args) == 2 &&
		types.Equal(types.Chase(rc.Args[1]), types.GoError) && !c.shadowedBuiltin("Result") {
		payload = types.Chase(rc.Args[0])
		resErr = true
		if oc, ok := payload.(*types.Con); ok && oc.Qual == "" && oc.Name == "Option" && len(oc.Args) == 1 &&
			!c.shadowedBuiltin("Option") {
			payload = types.Chase(oc.Args[0])
		}
	}
	var elems []types.Type
	if !types.Equal(payload, types.Unit) {
		if tp, ok := payload.(*types.Tuple); ok {
			elems = tp.Elems
		} else {
			elems = []types.Type{payload}
		}
	}
	want := len(elems)
	if resErr {
		want++
	}
	if len(raws) != want {
		return false
	}
	for i, e := range elems {
		e = types.Chase(e)
		if resErr {
			if oc, ok := e.(*types.Con); ok && oc.Qual == "" && oc.Name == "Option" && len(oc.Args) == 1 &&
				!c.shadowedBuiltin("Option") {
				e = types.Chase(oc.Args[0])
			}
		}
		if !c.methodBoundaryTypeMatch(e, raws[i], true) {
			return false
		}
	}
	return !resErr || types.Equal(types.Chase(raws[len(raws)-1]), types.GoError)
}

// methodRawTypeEqual is structural equality over the raw emitted
// spelling with one nominal distinction types.Equal cannot express:
// a file-local declaration shadowing a builtin name is not that
// builtin, even though both are unqualified Cons with the same name.
func (c *checker) methodRawTypeEqual(a, b types.Type) bool {
	a, b = types.Chase(a), types.Chase(b)
	if ac, ok := a.(*types.Con); ok && ac.Qual == "" && c.shadowedBuiltin(ac.Name) {
		return false
	}
	switch at := a.(type) {
	case *types.Con:
		bt, ok := b.(*types.Con)
		if !ok || at.Qual != bt.Qual || at.Name != bt.Name || len(at.Args) != len(bt.Args) {
			return false
		}
		for i := range at.Args {
			if !c.methodRawTypeEqual(at.Args[i], bt.Args[i]) {
				return false
			}
		}
		return true
	case *types.Go:
		bt, ok := b.(*types.Go)
		if !ok || at.Ref != bt.Ref || len(at.Args) != len(bt.Args) {
			return false
		}
		for i := range at.Args {
			if !c.methodRawTypeEqual(at.Args[i], bt.Args[i]) {
				return false
			}
		}
		return true
	case *types.Tuple:
		bt, ok := b.(*types.Tuple)
		if !ok || len(at.Elems) != len(bt.Elems) {
			return false
		}
		for i := range at.Elems {
			if !c.methodRawTypeEqual(at.Elems[i], bt.Elems[i]) {
				return false
			}
		}
		return true
	case *types.Func:
		bt, ok := b.(*types.Func)
		if !ok || len(at.Params) != len(bt.Params) {
			return false
		}
		for i := range at.Params {
			if !c.methodRawTypeEqual(at.Params[i].Type, bt.Params[i].Type) {
				return false
			}
		}
		return c.methodRawTypeEqual(at.Ret, bt.Ret)
	case *types.Meta, *types.Var:
		return types.Equal(a, b)
	default:
		panic("unreachable")
	}
}

// methodEmittedType renders the ordinary emitted type inside a
// container: the int/uint width families collapse to the 64-bit
// spellings goType emits there, while constructor shape is preserved.
func (c *checker) methodEmittedType(t types.Type) types.Type {
	t = types.Chase(t)
	switch t := t.(type) {
	case *types.Con:
		if t.Qual == "" {
			switch t.Name {
			case "Int", "Int64":
				if !c.shadowedBuiltin(t.Name) {
					return types.Int
				}
			case "Uint", "Uint64":
				if !c.shadowedBuiltin(t.Name) {
					return types.Uint
				}
			}
		}
		if len(t.Args) == 0 {
			return t
		}
		args := make([]types.Type, len(t.Args))
		for i, a := range t.Args {
			args[i] = c.methodEmittedType(a)
		}
		return &types.Con{Qual: t.Qual, Name: t.Name, Args: args}
	case *types.Go:
		if len(t.Args) == 0 {
			return t
		}
		args := make([]types.Type, len(t.Args))
		for i, a := range t.Args {
			args[i] = c.methodEmittedType(a)
		}
		return &types.Go{Ref: t.Ref, Args: args}
	case *types.Tuple:
		elems := make([]types.Type, len(t.Elems))
		for i, e := range t.Elems {
			elems[i] = c.methodEmittedType(e)
		}
		return &types.Tuple{Elems: elems}
	case *types.Func:
		ps := make([]types.FuncParam, len(t.Params))
		for i, p := range t.Params {
			ps[i] = types.FuncParam{Label: p.Label, Type: c.methodEmittedType(p.Type)}
		}
		return &types.Func{Params: ps, Ret: c.methodEmittedType(t.Ret)}
	case *types.Meta, *types.Var:
		return t
	default:
		panic("unreachable")
	}
}

// methodEmittedResults renders the raw results of a hand-written
// representation method (builtin Result/List). Unlike an @method
// wrapper there is no Gom boundary rewrite: a tuple is already the
// Go multi-result shape and every type keeps its emitted spelling.
func (c *checker) methodEmittedResults(ret types.Type) []types.Type {
	ret = types.Chase(ret)
	if types.Equal(ret, types.Unit) {
		return nil
	}
	if tp, ok := ret.(*types.Tuple); ok {
		out := make([]types.Type, len(tp.Elems))
		for i, e := range tp.Elems {
			out[i] = c.methodEmittedType(e)
		}
		return out
	}
	return []types.Type{c.methodEmittedType(ret)}
}

// gomMethodSetOf is the checker's single method-set oracle for
// Gom-side emitted types. A single `*T` keeps T's methods (the
// pointer/value receiver partition is applied by the caller); a
// pointer-to-pointer or pointer to an interface-defined type has the
// empty method set Go specifies. User records carry their declared
// @method table; builtin Result and List carry the methods of their
// hand-written Go representations. Option and user sums are sealed
// interfaces rather than concrete implementors, so concrete is false.
func (c *checker) gomMethodSetOf(t types.Type) ([]GomMethod, bool) {
	base := types.Chase(t)
	ptr := false
	if p, ok := base.(*types.Con); ok && p.Qual == "" && p.Name == "Ptr" && len(p.Args) == 1 &&
		!c.shadowedBuiltin("Ptr") {
		ptr = true
		base = types.Chase(p.Args[0])
		if q, ok := base.(*types.Con); ok && q.Qual == "" && q.Name == "Ptr" {
			return nil, true
		}
	}
	con, ok := base.(*types.Con)
	if !ok {
		return nil, false
	}
	if c.emittedInterfaceType(c.definedUnderlying(con)) {
		if ptr {
			return nil, true
		}
		return nil, false
	}
	if con.Qual == "" && con.Name == "Result" && len(con.Args) == 2 && !c.shadowedBuiltin("Result") {
		resultTag := types.GoNamed("github.com/podhmo/gom/stdlib/result", "ResultTag")
		return []GomMethod{
			{Name: "Tag", Sig: types.Fn(resultTag), Emitted: true},
			{Name: "IsOk", Sig: types.Fn(types.Bool), Emitted: true},
			{Name: "Unwrap", Sig: types.Fn(types.Tup(con.Args[0], con.Args[1])), Emitted: true},
		}, true
	}
	if con.Qual == "" && con.Name == "List" && len(con.Args) == 1 && !c.shadowedBuiltin("List") {
		el := con.Args[0]
		return []GomMethod{
			{Name: "Head", Sig: types.Fn(el), Emitted: true},
			{Name: "Tail", Sig: types.Fn(types.List(el)), Emitted: true},
			{Name: "ToSlice", Sig: types.Fn(types.GoSlice(c.methodEmittedType(el))), Emitted: true},
		}, true
	}
	if ti, ok := c.tyCons[conKey{qual: con.Qual, name: con.Name}]; ok && ti.kind == kindSum &&
		!(con.Qual == "" && con.Name == "Result") {
		return nil, false
	}
	return c.gomMethodsOf(t), true
}

// methodWidthResults pairs spread result elements with the raw
// results positionally, each a root position of the emitted
// signature.
func (c *checker) methodWidthResults(elems, raw []types.Type) bool {
	if len(elems) > len(raw) {
		return false
	}
	for i, e := range elems {
		if !c.methodWidthOk(e, raw[i], true) {
			return false
		}
	}
	return true
}

// methodViewEqual is types.Equal with the int family relaxed at
// leaf positions: gom `Int` and `Int64` are interchangeable here
// because the gom view cannot tell which one an interface position
// asked for — the raw width pass decides that.
func (c *checker) methodViewEqual(a, b types.Type) bool {
	// The interface side is always the builtin — goimport folds the
	// raw signature with the builtin constructors, no file-local
	// declaration can reach it. The user side only counts when its
	// spelling is not shadowed: a file-local `type Int` is never
	// the builtin the interface carries, so it must not relax into
	// — or structurally coincide with — the interface's int leaf.
	if methodBuiltinInt(b) {
		if c.methodIntFamily(a) {
			return true
		}
		if con, ok := types.Chase(a).(*types.Con); ok && con.Qual == "" &&
			(con.Name == "Int" || con.Name == "Int64") {
			return false
		}
	}
	if methodBuiltinUint(b) {
		if c.methodUintFamily(a) {
			return true
		}
		if con, ok := types.Chase(a).(*types.Con); ok && con.Qual == "" &&
			(con.Name == "Uint" || con.Name == "Uint64") {
			return false
		}
	}
	ac, bc := types.Chase(a), types.Chase(b)
	switch at := ac.(type) {
	case *types.Con:
		bt, ok := bc.(*types.Con)
		if !ok || at.Qual != bt.Qual || at.Name != bt.Name || len(at.Args) != len(bt.Args) {
			return types.Equal(ac, bc)
		}
		for i := range at.Args {
			if !c.methodViewEqual(at.Args[i], bt.Args[i]) {
				return false
			}
		}
		return true
	case *types.Tuple:
		bt, ok := bc.(*types.Tuple)
		if !ok || len(at.Elems) != len(bt.Elems) {
			return false
		}
		for i := range at.Elems {
			if !c.methodViewEqual(at.Elems[i], bt.Elems[i]) {
				return false
			}
		}
		return true
	case *types.Func:
		bt, ok := bc.(*types.Func)
		if !ok || len(at.Params) != len(bt.Params) {
			return false
		}
		for i := range at.Params {
			if !c.methodViewEqual(at.Params[i].Type, bt.Params[i].Type) {
				return false
			}
		}
		return c.methodViewEqual(at.Ret, bt.Ret)
	case *types.Meta, *types.Var, *types.Go:
		return types.Equal(ac, bc)
	default:
		panic("unreachable")
	}
}

// methodBuiltinInt reports whether t is structurally a builtin
// int-family constructor — used for the interface side, whose
// types goimport builds with the real builtins regardless of what
// the checked file shadows.
func methodBuiltinInt(t types.Type) bool {
	c, ok := types.Chase(t).(*types.Con)
	if !ok || c.Qual != "" {
		return false
	}
	return c.Name == "Int" || c.Name == "Int64"
}

// methodBuiltinUint is methodBuiltinInt for the uint family.
func methodBuiltinUint(t types.Type) bool {
	c, ok := types.Chase(t).(*types.Con)
	if !ok || c.Qual != "" {
		return false
	}
	return c.Name == "Uint" || c.Name == "Uint64"
}

// methodIntFamily reports whether t is one of the builtin integer
// types the gom view conflates at the Go boundary — `Int` (the
// fold of Go's `int` and `int64`) and `Int64`. A file-local type
// shadowing the builtin name is not the builtin: its emit carries
// none of the builtin's widths.
func (c *checker) methodIntFamily(t types.Type) bool {
	con, ok := types.Chase(t).(*types.Con)
	if !ok || con.Qual != "" {
		return false
	}
	if con.Name != "Int" && con.Name != "Int64" {
		return false
	}
	return !c.shadowedBuiltin(con.Name)
}

// methodUintFamily is methodIntFamily for `Uint`/`Uint64`.
func (c *checker) methodUintFamily(t types.Type) bool {
	con, ok := types.Chase(t).(*types.Con)
	if !ok || con.Qual != "" {
		return false
	}
	if con.Name != "Uint" && con.Name != "Uint64" {
		return false
	}
	return !c.shadowedBuiltin(con.Name)
}

// methodWidthOk reports whether the declared type u emits the
// boundary width the interface's raw position r requires, mirroring
// the emit rules exactly: at a root position (a parameter or result
// type itself) methodType spells `Int` as `int` and `Int64` as
// `int64`; inside a container the element emits through goType
// instead, where both spell `int64` — so a nested raw `int64`
// admits either, and a nested raw `int` admits neither (no
// container spelling emits it). Only the int/uint widths can disagree —
// everything else either compares equal in the gom view already or
// has no method-boundary spelling.
func (c *checker) methodWidthOk(u, r types.Type, root bool) bool {
	uc, rc := types.Chase(u), types.Chase(r)
	if gc, ok := rc.(*types.Con); ok && gc.Qual == "Go" && gc.Name == "Int" {
		// A raw `int` position: only the root spelling `Int`
		// emits `int`; nested int-family types emit `int64`.
		if root {
			return types.Equal(uc, types.Int) && !c.shadowedBuiltin("Int")
		}
		return !c.methodIntFamily(uc)
	}
	if types.Equal(rc, types.Int) {
		// A raw `int64` position: the root wants `Int64`
		// (gom `Int` spells `int` there); nested, both spellings
		// emit `int64` — the relaxed view comparison has already
		// pinned u to the int family at this position.
		if root {
			return types.Equal(uc, types.Int64) && !c.shadowedBuiltin("Int64")
		}
		return true
	}
	if gc, ok := rc.(*types.Con); ok && gc.Qual == "Go" && gc.Name == "Uint" {
		if root {
			return types.Equal(uc, types.Uint) && !c.shadowedBuiltin("Uint")
		}
		return !c.methodUintFamily(uc)
	}
	if types.Equal(rc, types.Uint) {
		if root {
			return types.Equal(uc, types.Uint64) && !c.shadowedBuiltin("Uint64")
		}
		return true
	}
	// Containers pair element-wise when the shapes mirror — a
	// `List Int` element emits through goType, so the width rule
	// recurses with root cleared.
	ucon, uok := uc.(*types.Con)
	rcon, rok := rc.(*types.Con)
	if uok && rok && len(ucon.Args) == len(rcon.Args) {
		for i := range ucon.Args {
			if !c.methodWidthOk(ucon.Args[i], rcon.Args[i], false) {
				return false
			}
		}
	}
	return true
}

// gomMethodsOf collects the declared Go methods of the Gom
// constructor behind t — in-package declarations from the checker's
// own table, imported ones through GomMethodSource.
func (c *checker) gomMethodsOf(t types.Type) []GomMethod {
	base := types.Chase(t)
	if p, ok := base.(*types.Con); ok && p.Qual == "" && p.Name == "Ptr" && len(p.Args) == 1 {
		base = types.Chase(p.Args[0])
	}
	con, ok := base.(*types.Con)
	if !ok {
		return nil
	}
	if con.Qual == "" {
		return c.methods[conKey{qual: "", name: con.Name}]
	}
	if src, ok := c.src.(GomMethodSource); ok {
		ms, _ := src.GomMethodsOf(con)
		return ms
	}
	return nil
}

package check

// @method — a Gom record type can declare the Go methods it
// implements (docs/decisions/2026-11-21-go-iface-impl.md). The
// declaration's first parameter is the receiver; codegen emits the
// ordinary function plus a forwarding Go method. checkMethodDecl
// validates the declaration shape and records the method on the
// receiver's constructor; implementsIface is the conformance test a
// Go interface boundary applies.

import (
	"fmt"
	"go/ast"

	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
)

// GomMethod is one declared Go method of a Gom type — recorded per
// receiver for conformance checks and .gomi round-trips.
type GomMethod struct {
	Name    string      // Go method name — verbatim `@method(GoName)` or core.ExportName of the fn's name
	GomName string      // declaring Gom fn name; empty for hand-written representation methods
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
	// Variadic marks a Go variadic method. Gom @method cannot
	// declare variadic parameters, so no emitted method can conform
	// to one even when the final slice type structurally matches.
	Variadic bool
}

// checkMethodDecl validates an @method fn declaration and records
// its method under the receiver's constructor. v1 admits value or
// pointer receivers to an own-package, non-generic record type. In a
// .gomi the receiver may instead be an abstract type: the declaration
// is the contract that the hidden implementation is such a record.
// Result returns must keep the GoError payload either way (E0420 on
// violation).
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
	if p, ok := base.(*types.Con); ok && len(p.Args) == 1 && c.isBuiltinCon(p, "Ptr") {
		ptrRecv = true
		base = types.Chase(p.Args[0])
	}
	rc, ok := base.(*types.Con)
	if !ok || rc.Qual != "" {
		fail("an \"@method\" receiver must be a record type declared in this package")
		return
	}
	ti, ok := c.tyCons[conKey{qual: "", name: rc.Name}]
	if !ok || (ti.kind != kindRecord && ti.kind != kindAbstract) {
		fail("an \"@method\" receiver must be a record type declared in this package")
		return
	}
	if len(ti.params) > 0 {
		fail("an \"@method\" receiver cannot be a generic record type: Go methods cannot take type parameters")
		return
	}
	if len(ti.fields) == 1 {
		underlying := c.definedUnderlying(rc)
		if _, isVar := types.Chase(ti.fields[0].typ).(*types.Var); !isVar {
			name := metaNamer()
			receiver := types.Display(rc, name)
			underlyingDisplay := types.Display(underlying, name)
			workaround := "use a real second field when one exists, otherwise a documented marker field"
			if c.emittedPointerType(underlying) {
				c.diags.Add(diag.Error("E0420",
					"an \"@method\" receiver cannot be a one-field record whose emitted underlying type is a pointer; use a multi-field record wrapper").
					At(d.Sp).
					Set("receiver", receiver).
					Set("underlying", underlyingDisplay).
					Set("underlying_kind", "pointer").
					Set("workaround", "multi-field-record-wrapper").
					Set("workaround_detail", workaround))
				return
			}
			if c.emittedInterfaceType(underlying) {
				c.diags.Add(diag.Error("E0420",
					"an \"@method\" receiver cannot be a one-field record whose emitted underlying type is an interface; use a multi-field record wrapper").
					At(d.Sp).
					Set("receiver", receiver).
					Set("underlying", underlyingDisplay).
					Set("workaround", "multi-field-record-wrapper").
					Set("workaround_detail", workaround))
				return
			}
			if c.foreignAbstractType(underlying) {
				c.diags.Add(diag.Error("E0420",
					"an \"@method\" receiver cannot be a one-field record whose emitted underlying type may be an interface hidden behind an abstract type; use a multi-field record wrapper").
					At(d.Sp).
					Set("receiver", receiver).
					Set("underlying", underlyingDisplay).
					Set("underlying_kind", "abstract").
					Set("workaround", "multi-field-record-wrapper").
					Set("workaround_detail", workaround))
				return
			}
		}
	}
	if rt, ok := types.Chase(sig.Ret).(*types.Con); ok && rt.Qual == "" && rt.Name == "Result" && !c.shadowedBuiltin("Result") {
		// `Result T GoError` emits `(T, error)` — the method unwraps
		// via result.ToGo. Any other Err payload has no interface
		// counterpart and stays rejected.
		okRes := len(rt.Args) == 2 && c.isBuiltinCon(rt.Args[1], "GoError")
		if !okRes {
			fail("an \"@method\" function cannot return Result with a non-GoError payload: the (T, error) pair has no interface counterpart")
			return
		}
		if okRes && len(rt.Args) == 2 {
			if bad := c.methodOptionPayloadNonNilable(types.Chase(rt.Args[0])); bad != "" {
				fail(bad)
				return
			}
		}
	}
	if c.methods == nil {
		c.methods = map[conKey][]GomMethod{}
	}
	// Unit parameters carry no Go meaning — drop them like the
	// emitted method wrapper does.
	var ps []types.FuncParam
	for _, fp := range sig.Params[1:] {
		if c.isBuiltinCon(types.Chase(fp.Type), "Unit") {
			continue
		}
		ps = append(ps, fp)
	}
	key := conKey{qual: "", name: rc.Name}
	mname := d.MethodName
	if mname == "" {
		mname = core.ExportName(sym.Name)
	}
	owner := fmt.Sprintf("record type %q", rc.Name)
	for _, prev := range c.methods[key] {
		if prev.Name != mname {
			continue
		}
		c.memberCollisionAt(d.Sp,
			fmt.Sprintf("%s methods %q and %q both emit Go member %q", owner, prev.GomName, sym.Name, mname),
			owner, mname, []string{fmt.Sprintf("method %q", prev.GomName), fmt.Sprintf("method %q", sym.Name)})
		return
	}
	if recordEmitsStruct(ti) {
		for _, f := range ti.fields {
			if memberFieldGoName(f) != mname {
				continue
			}
			c.memberCollisionAt(d.Sp,
				fmt.Sprintf("%s members %s and method %q both emit Go member %q", owner, memberFieldDesc(f), sym.Name, mname),
				owner, mname, []string{memberFieldDesc(f), fmt.Sprintf("method %q", sym.Name)})
			return
		}
	}
	c.methods[key] = append(c.methods[key], GomMethod{
		Name:    mname,
		GomName: sym.Name,
		// Not types.Fn: the method boundary must preserve the declared
		// parameter/result split. Fn would flatten a function-typed
		// result into extra parameters and misstate the emitted Go
		// method shape.
		Sig:     &types.Func{Params: ps, Ret: sig.Ret},
		PtrRecv: ptrRecv,
	})
}

// foreignAbstractType reports whether t names an imported .gomi
// abstract declaration. Unlike emittedInterfaceType, this does not claim
// the representation is an interface; it marks it as unknowable even to
// the implementation compile. Same-package abstract declarations are not
// included: their implementation compile sees the concrete body.
func (c *checker) foreignAbstractType(t types.Type) bool {
	con, ok := types.Chase(t).(*types.Con)
	if !ok || con.Qual == "" {
		return false
	}
	ti, ok := c.tyCons[conKey{qual: con.Qual, name: con.Name}]
	return ok && ti.kind == kindAbstract
}

// emittedPointerType reports whether t's emitted Go representation is a
// pointer. Builtin Ptr and Ref are pointers only when their names are
// not shadowed; named Go types need the go/types oracle. Unknown named
// shapes return false rather than rejecting a valid receiver underlying.
func (c *checker) emittedPointerType(t types.Type) bool {
	switch t := types.Chase(t).(type) {
	case *types.Con:
		return t.Qual == "" && len(t.Args) == 1 &&
			(t.Name == "Ptr" && !c.shadowedBuiltin("Ptr") || t.Name == "Ref" && !c.shadowedBuiltin("Ref"))
	case *types.Go:
		if src, ok := c.src.(PointerUnderlyingSource); ok {
			return src.GoUnderlyingIsPointer(t)
		}
	case *types.Func, *types.Meta, *types.Tuple, *types.Var:
		return false
	default:
		panic("unreachable")
	}
	return false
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
// types.Equal compares the flattened curried forms). Interfaces visible
// through this oracle are cross-package interfaces, so a required
// unexported (package-scoped) method is never satisfiable here.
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
	if p, ok := types.Chase(got).(*types.Con); ok && p.Qual == "" && len(p.Args) == 1 &&
		(p.Name == "Ptr" && !c.shadowedBuiltin("Ptr") || p.Name == "Ref" && !c.shadowedBuiltin("Ref")) {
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
		// The interface oracle is cross-package only: same-package
		// handwritten interfaces are not visible through `import go`.
		// An unexported method name is package-scoped in Go, so no
		// implementation in this or another Gom package can satisfy it
		// at this boundary, even when its name happens to match.
		if !ast.IsExported(n.Name) {
			return false
		}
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
	// A source without the raw view cannot tell widths apart;
	// fall back to the exact gom-view comparison the check
	// used before the width pass (the relaxed comparison
	// would admit spellings whose emit the source cannot
	// vouch for).
	return types.Equal(s, n.Sig)
}

// methodRawSigMatch compares the method the compiler will emit with
// the interface's raw signature. The comparison happens after the
// method-boundary spelling is applied, so the Gom views `List Int`
// and `Go.Slice Int` (both `[]int64` at a parameter/result root) are
// the same method type while root `Int` (`int`) and `Int64` (`int64`)
// stay distinct.
func (c *checker) methodRawSigMatch(s *types.Func, n InterfaceMethod, emitted bool) bool {
	if n.Variadic {
		return false
	}
	if len(s.Params) != len(n.RawParams) {
		return false
	}
	for i, p := range s.Params {
		if emitted {
			if !c.methodRawTypeEqual(c.methodEmittedType(p.Type), n.RawParams[i]) {
				return false
			}
		} else if !c.methodBoundaryParamTypeMatch(p.Type, n.RawParams[i]) {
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
// emits exactly the raw type r at a method boundary position. The
// comparison uses the emitted Go type identity rather than the
// surface constructor: rune/int32, byte/uint8, Array/Go.Slice, and
// Ref/Ptr are the same Go types, while a file-local declaration that
// shadows a builtin name is never that builtin.
func (c *checker) methodBoundaryTypeMatch(u, r types.Type, root bool) bool {
	if c.typeHasShadowedBuiltin(u) {
		return false
	}
	emitted := c.methodBoundaryEmittedType(u, root)
	return types.Equal(c.methodCanonicalType(emitted), c.methodCanonicalType(r))
}

// typeHasShadowedBuiltin reports whether t mentions a file-local
// declaration whose name steals a builtin constructor. Such a type is
// nominal in generated Go even though types.GoRepr would spell the
// builtin leaf of the same name.
func (c *checker) typeHasShadowedBuiltin(t types.Type) bool {
	switch t := types.Chase(t).(type) {
	case *types.Con:
		if t.Qual == "" && c.shadowedBuiltin(t.Name) {
			return true
		}
		for _, a := range t.Args {
			if c.typeHasShadowedBuiltin(a) {
				return true
			}
		}
	case *types.Go:
		for _, a := range t.Args {
			if c.typeHasShadowedBuiltin(a) {
				return true
			}
		}
	case *types.Tuple:
		for _, e := range t.Elems {
			if c.typeHasShadowedBuiltin(e) {
				return true
			}
		}
	case *types.Func:
		for _, p := range t.Params {
			if c.typeHasShadowedBuiltin(p.Type) {
				return true
			}
		}
		return c.typeHasShadowedBuiltin(t.Ret)
	case *types.Meta, *types.Var:
		return false
	default:
		panic("unreachable")
	}
	return false
}

// methodCanonicalType rewrites an internal type spelling to the
// canonical structural form of the Go type it emits. Predeclared
// aliases and representation-sharing constructors collapse
// (Char/rune/int32, Array/Go.Slice, Ref/Ptr, the int/uint width
// families). A Gom function value becomes the nested unary Go func
// chain codegen emits; `Go.FuncN` is already the flat Go func form.
func (c *checker) methodCanonicalType(t types.Type) types.Type {
	t = types.Chase(t)
	switch t := t.(type) {
	case *types.Con:
		if t.Qual == "" && !c.shadowedBuiltin(t.Name) {
			switch t.Name {
			case "Int", "Int64":
				return types.Int
			case "Uint", "Uint64":
				return types.Uint
			case "Char":
				return types.Int32
			case "Array":
				if len(t.Args) == 1 {
					return types.GoSlice(c.methodCanonicalType(t.Args[0]))
				}
			case "Ref", "Ptr":
				if len(t.Args) == 1 {
					return types.Ptr(c.methodCanonicalType(t.Args[0]))
				}
			}
		}
		if len(t.Args) == 0 {
			return t
		}
		args := make([]types.Type, len(t.Args))
		for i, a := range t.Args {
			args[i] = c.methodCanonicalType(a)
		}
		return &types.Con{Qual: t.Qual, Name: t.Name, Args: args}
	case *types.Go:
		if len(t.Args) == 0 {
			return t
		}
		args := make([]types.Type, len(t.Args))
		for i, a := range t.Args {
			args[i] = c.methodCanonicalType(a)
		}
		return t.WithArgs(args)
	case *types.Tuple:
		elems := make([]types.Type, len(t.Elems))
		for i, e := range t.Elems {
			elems[i] = c.methodCanonicalType(e)
		}
		return &types.Tuple{Elems: elems}
	case *types.Func:
		ret := c.methodCanonicalType(t.Ret)
		if len(t.Params) == 0 {
			return types.GoFunc(0, ret)
		}
		for i := len(t.Params) - 1; i >= 0; i-- {
			ret = types.GoFunc(1, c.methodCanonicalType(t.Params[i].Type), ret)
		}
		return ret
	case *types.Meta, *types.Var:
		return t
	default:
		panic("unreachable")
	}
}

// methodBoundaryEmittedType applies the root-only boundary spelling
// before the ordinary emitted-container spelling.
func (c *checker) methodBoundaryEmittedType(t types.Type, root bool) types.Type {
	t = types.Chase(t)
	if root {
		if con, ok := t.(*types.Con); ok && con.Qual == "" && !c.shadowedBuiltin(con.Name) {
			switch {
			case con.Name == "List" && len(con.Args) == 1:
				return types.GoSlice(c.methodEmittedType(con.Args[0]))
			case con.Name == "Int":
				return types.GoInt
			case con.Name == "Uint":
				return types.GoUint
			}
		}
	}
	return c.methodEmittedType(t)
}

// methodBoundaryParamTypeMatch is methodBoundaryTypeMatch for an
// @method parameter. Only this position uses codegen's flat func
// spelling for a ≥2-arrow type; method results keep the curried repr.
func (c *checker) methodBoundaryParamTypeMatch(u, r types.Type) bool {
	if c.typeHasShadowedBuiltin(u) {
		return false
	}
	emitted := c.methodBoundaryEmittedType(u, true)
	if _, ok := types.Chase(u).(*types.Func); ok {
		emitted = c.methodEmittedTypeForMethod(emitted)
	}
	return types.Equal(c.methodCanonicalType(emitted), c.methodCanonicalType(r))
}

// methodEmittedTypeForMethod is methodEmittedType plus the method
// wrapper's flat representation of a multi-arrow parameter type.
// Ordinary Gom values curry, but codegen flattens a ≥2-arrow @method
// parameter into one Go func type.
func (c *checker) methodEmittedTypeForMethod(t types.Type) types.Type {
	if f, ok := types.Chase(t).(*types.Func); ok {
		var ps []types.Type
		ret := types.Type(f)
		arity := 0
		for {
			g, ok := types.Chase(ret).(*types.Func)
			if !ok {
				break
			}
			for _, p := range g.Params {
				ps = append(ps, c.methodEmittedType(p.Type))
				arity++
			}
			ret = g.Ret
		}
		if arity >= 2 {
			args := append(ps, c.methodEmittedType(ret))
			return types.GoFunc(arity, args...)
		}
	}
	return c.methodEmittedType(t)
}

// methodOptionPayloadNonNilable validates the Option positions a
// `Result _ GoError` method unwraps into nil-able Go results. The
// payload rules mirror `Go.funcN`: a direct Option payload and each
// Option element of a tuple payload must have a nil-able raw Go view,
// or codegen would write `T(nil)` for a non-nilable T.
func (c *checker) methodOptionPayloadNonNilable(payload types.Type) string {
	if c.isBuiltinCon(types.Chase(payload), "Unit") {
		return ""
	}
	var elems []types.Type
	if tup, ok := payload.(*types.Tuple); ok {
		elems = tup.Elems
	} else {
		elems = []types.Type{payload}
	}
	for _, el := range elems {
		oc, ok := types.Chase(el).(*types.Con)
		if !ok || oc.Qual != "" || oc.Name != "Option" || len(oc.Args) != 1 || c.shadowedBuiltin("Option") {
			continue
		}
		p := types.Chase(oc.Args[0])
		raw, reason := c.goFuncRawView(p)
		if reason != "" || !c.goRawNilable(raw) {
			return fmt.Sprintf("an \"@method\" Result payload is invalid: `Option %s`'s payload is not nil-able — `None` cannot map to a Go value", types.Display(p, metaNamer()))
		}
	}
	return ""
}

// methodBoundaryResultsMatch is methodBoundaryTypeMatch over the raw
// result list, applying the same Result/tuple spreading codegen uses
// for method wrappers.
func (c *checker) methodBoundaryResultsMatch(ret types.Type, raws []types.Type) bool {
	ret = types.Chase(ret)
	payload := ret
	resErr := false
	if rc, ok := ret.(*types.Con); ok && rc.Qual == "" && rc.Name == "Result" && len(rc.Args) == 2 &&
		c.isBuiltinCon(rc.Args[1], "GoError") && !c.shadowedBuiltin("Result") {
		payload = types.Chase(rc.Args[0])
		resErr = true
		if oc, ok := payload.(*types.Con); ok && oc.Qual == "" && oc.Name == "Option" && len(oc.Args) == 1 &&
			!c.shadowedBuiltin("Option") {
			payload = types.Chase(oc.Args[0])
		}
	}
	var elems []types.Type
	if !c.isBuiltinCon(types.Chase(payload), "Unit") {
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

// methodRawTypeEqual compares concrete emitted method types by their
// Go type identity. CanonGoRepr collapses the predeclared aliases
// (rune/int32, byte/uint8); GoRepr already gives Array and Go.Slice
// the same slice spelling and renders unary Gom functions in the same
// shape as the corresponding Go func type.
func (c *checker) methodRawTypeEqual(a, b types.Type) bool {
	if c.typeHasShadowedBuiltin(a) || c.typeHasShadowedBuiltin(b) {
		return false
	}
	return types.Equal(c.methodCanonicalType(a), c.methodCanonicalType(b))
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
		if t.Qual == "" && !c.shadowedBuiltin(t.Name) {
			switch {
			case t.Name == "Char":
				return types.Int32
			case t.Name == "Array" && len(t.Args) == 1:
				return types.GoSlice(c.methodEmittedType(t.Args[0]))
			case t.Name == "Ref" && len(t.Args) == 1:
				return types.Ptr(c.methodEmittedType(t.Args[0]))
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
		return t.WithArgs(args)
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
	if p, ok := base.(*types.Con); ok && p.Qual == "" && len(p.Args) == 1 &&
		(p.Name == "Ptr" && !c.shadowedBuiltin("Ptr") || p.Name == "Ref" && !c.shadowedBuiltin("Ref")) {
		ptr = true
		base = types.Chase(p.Args[0])
		if q, ok := base.(*types.Con); ok && q.Qual == "" && (q.Name == "Ptr" || q.Name == "Ref") {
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
	if ti, ok := c.tyCons[conKey{qual: con.Qual, name: con.Name}]; ok && ti.kind == kindAbstract {
		// An abstract export usually hides whether the implementation
		// emits a struct or a sealed interface. A @method contract in
		// the interface is stronger evidence: the hidden implementation
		// must be a record carrying that method set.
		if ms := c.gomMethodsOf(t); len(ms) > 0 {
			return ms, true
		}
		return nil, false
	}
	if ti, ok := c.tyCons[conKey{qual: con.Qual, name: con.Name}]; ok && ti.kind == kindSum &&
		!(con.Qual == "" && con.Name == "Result") {
		return nil, false
	}
	return c.gomMethodsOf(t), true
}

// gomExactMethodSetOf is the type-test form of gomMethodSetOf.
// Interface satisfaction can use the visible method contract as a lower
// bound: one matching declared method is enough evidence for that
// method. Type-test impossibility needs the stronger exact method set,
// because a hidden physical method may make an otherwise absent
// interface method present. An imported Gom type's .gomi is only the
// visible contract — private methods can remain in the generated Go —
// and an abstract declaration hides the implementation even when it
// carries method contracts, so neither is exact here. Local records
// and the compiler-owned Result/List representations are exact.
func (c *checker) gomExactMethodSetOf(t types.Type) ([]GomMethod, bool) {
	ms, concrete := c.gomMethodSetOf(t)
	if !concrete {
		return nil, false
	}
	base := types.Chase(t)
	ptr := false
	if p, ok := base.(*types.Con); ok && p.Qual == "" && len(p.Args) == 1 &&
		(p.Name == "Ptr" && !c.shadowedBuiltin("Ptr") || p.Name == "Ref" && !c.shadowedBuiltin("Ref")) {
		ptr = true
		base = types.Chase(p.Args[0])
		if q, ok := base.(*types.Con); ok && q.Qual == "" && (q.Name == "Ptr" || q.Name == "Ref") {
			return ms, true // pointer-to-pointer has Go's empty method set
		}
	}
	con, ok := base.(*types.Con)
	if !ok {
		return nil, false
	}
	if c.emittedInterfaceType(c.definedUnderlying(con)) {
		if ptr {
			return ms, true // pointer to an interface type has Go's empty method set
		}
		return nil, false
	}
	if con.Qual == "" && con.Name == "Result" && len(con.Args) == 2 && !c.shadowedBuiltin("Result") {
		return ms, true
	}
	if con.Qual == "" && con.Name == "List" && len(con.Args) == 1 && !c.shadowedBuiltin("List") {
		return ms, true
	}
	if con.Qual != "" {
		return nil, false
	}
	if ti, ok := c.tyCons[conKey{qual: con.Qual, name: con.Name}]; ok && ti.kind == kindAbstract {
		return nil, false
	}
	return ms, true
}

// gomMethodSetUnproven reports whether hidden physical methods can
// exist beyond the checker's visible contract. This is separate from
// concreteness: an imported abstract type can still be a concrete
// record implementor, but its exact method set is unknown.
func (c *checker) gomMethodSetUnproven(t types.Type) bool {
	base := types.Chase(t)
	if p, ok := base.(*types.Con); ok && p.Qual == "" && len(p.Args) == 1 &&
		(p.Name == "Ptr" && !c.shadowedBuiltin("Ptr") || p.Name == "Ref" && !c.shadowedBuiltin("Ref")) {
		base = types.Chase(p.Args[0])
	}
	con, ok := base.(*types.Con)
	if !ok {
		return false
	}
	ti, ok := c.tyCons[conKey{qual: con.Qual, name: con.Name}]
	if !ok {
		return false
	}
	return con.Qual != "" || ti.kind == kindAbstract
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

// gomMethodsOf collects the declared Go methods of the Gom
// constructor behind t — in-package declarations from the checker's
// own table, imported ones through GomMethodSource.
func (c *checker) gomMethodsOf(t types.Type) []GomMethod {
	base := types.Chase(t)
	if p, ok := base.(*types.Con); ok && p.Qual == "" && len(p.Args) == 1 &&
		(p.Name == "Ptr" && !c.shadowedBuiltin("Ptr") || p.Name == "Ref" && !c.shadowedBuiltin("Ref")) {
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

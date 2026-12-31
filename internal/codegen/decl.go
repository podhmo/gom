package codegen

import (
	"fmt"
	"go/ast"
	"go/printer"
	"sort"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/types"
)

// This file emits the Go declarations a Core IR file lowers to
// (docs/design.md section 4): function and value declarations, test
// functions for the _test.go half, and the type declarations — the
// sealed-interface ADT of P0-1, the struct of TRecord, the alias of
// TAlias. TAbstract produces nothing (its representation is settled
// by its consumers, decl.go).

// decl emits one top-level declaration into the generator's buffer.
func (g *gen) decl(d core.Decl) {
	switch d := d.(type) {
	case *core.FuncDecl:
		if d.Extern {
			// An `@extern fn` emits no implementation, but its
			// backing still needs a compile-time use: the witness
			// assigns the hand-written function to the declared
			// Go signature even when no Gom caller exists.
			g.externFnWitness(d)
		} else {
			g.funcDecl(d)
		}
	case *core.VarDecl:
		g.varDecl(d)
	case *core.TypeDecl:
		g.typeDecl(d)
	case *core.TestDecl:
		panic("codegen: TestDecl must be emitted to the test half")
	default:
		panic("unreachable")
	}
}

// funcDecl emits `func name[A any](p T, ...) Res { ... }` — the
// declared arity in, the residual type out (P0-2). The program
// entry — `fn main () -> Unit` in `package main` — is marked by
// lowering on FuncDecl.IsEntry (design.md section 2.1: codegen does
// not re-derive language rules); it emits as `func main()` with the
// body discarded.
func (g *gen) funcDecl(d *core.FuncDecl) {
	g.line(d.Sp)
	if d.IsEntry {
		g.raw("func main()")
		g.open()
		g.funcBody(d.Fn, discard)
		g.close()
		g.nl()
		return
	}
	g.raw("func " + g.symName(d.Sym))
	g.typeParams(d.TypeParams)
	g.raw("(")
	if d.Sym != nil && d.Sym.TestContext {
		// A context-needing test helper's hidden first parameter is
		// implementation-only: its Gom type and Core signature keep
		// the user-declared parameters. The fixed name is reserved
		// during declaration indexing so user binders cannot collide.
		g.raw("gomTestT *" + g.pkgQual("testing") + "T")
		if len(d.Fn.Params) > 0 {
			g.raw(", ")
		}
	}
	g.paramsFlat(d.Fn.Params)
	g.raw(") ")
	g.resultSig(d.Fn.ResidualType(), d.Fn.Body)
	g.open()
	if len(d.TypeParams) > 0 && funcUsesRuntimeShow(d.Fn) {
		for _, name := range g.showInitTypes {
			g.raw(showInitName(name) + "()")
			g.nl()
		}
	}
	savedTName := g.testTName
	if d.Sym != nil && d.Sym.TestContext {
		g.testTName = "gomTestT"
	}
	g.funcBody(d.Fn, ret)
	g.testTName = savedTName
	g.close()
	g.nl()
	if d.Method {
		g.methodDecl(d)
	}
}

// methodDecl emits the Go method half of an @method fn — the
// receiver-takes-first forwarding wrapper that makes the record
// satisfy a Go interface (decisions/2026-11-21-go-iface-impl). Unit
// parameters drop out: no interface method takes one.
func (g *gen) methodDecl(d *core.FuncDecl) {
	fn := d.Fn
	recv := fn.Params[0]
	// Discarded params still need a name in the wrapper — the
	// forwarded value is what the inner function ignores, not the
	// method signature.
	nameOf := func(b *core.Bind) string {
		if b.Discard {
			return g.fresh("arg")
		}
		return g.bindName(b)
	}
	var rest []*core.Bind
	for _, b := range fn.Params[1:] {
		if g.methodBuiltin(types.Chase(b.Typ), types.Unit, "Unit") {
			continue
		}
		rest = append(rest, b)
	}
	names := map[*core.Bind]string{recv: nameOf(recv)}
	for _, b := range rest {
		names[b] = nameOf(b)
	}
	g.line(d.Sp)
	g.raw("func (" + names[recv] + " ")
	g.typ(g.goType(recv.Typ))
	mname := d.MethodName
	if mname == "" {
		mname = core.ExportName(d.Sym.Name)
	}
	g.raw(") " + mname + "(")
	for i, b := range rest {
		if i > 0 {
			g.raw(", ")
		}
		g.raw(names[b] + " ")
		if flatArity(b.Typ) >= 2 {
			g.typ(g.flatFuncType(b.Typ))
		} else {
			g.typ(g.methodType(b.Typ))
		}
	}
	g.raw(") ")
	res := d.Fn.ResidualType()
	// `Result T GoError` unwraps to the method's (T, error) pair —
	// `Result Unit GoError` to a bare error (spec §8.7).
	resT, resErr := g.methodResult(res)
	// outs is the flat boundary result list before the trailing
	// error: a Tuple residual spreads into individual results like
	// Go's own (A, B) form; opt marks a `Result (Option T) GoError`
	// Ok payload, which unwraps Some→v / None→nil.
	var outs []types.Type
	var resOpt bool
	payload := res
	if resErr {
		payload = resT
		if o := g.optionElem(payload); o != nil {
			payload, resOpt = o, true
		}
	}
	switch {
	case g.methodBuiltin(types.Chase(payload), types.Unit, "Unit"):
		// `Result Unit GoError` → bare `error`; plain Unit → no result.
	case resErr || !g.methodBuiltin(types.Chase(res), types.Unit, "Unit"):
		if tup, ok := types.Chase(payload).(*types.Tuple); ok {
			outs = tup.Elems
		} else {
			outs = []types.Type{payload}
		}
	}
	if resErr || len(outs) > 1 {
		g.raw("(")
		for i, o := range outs {
			if i > 0 {
				g.raw(", ")
			}
			if oe := g.optionElem(o); resErr && oe != nil {
				g.typ(g.methodType(oe))
			} else {
				g.typ(g.methodType(o))
			}
		}
		if resErr {
			if len(outs) > 0 {
				g.raw(", ")
			}
			g.raw("error")
		}
		g.raw(")")
	} else if len(outs) == 1 {
		g.typ(g.methodType(outs[0]))
	}
	g.open()
	call := g.symName(d.Sym) + "(" + names[recv]
	for _, b := range fn.Params[1:] {
		if g.methodBuiltin(types.Chase(b.Typ), types.Unit, "Unit") {
			call += ", struct{}{}"
			continue
		}
		call += ", " + g.methodArg(names[b], b.Typ)
	}
	call += ")"
	switch {
	case resErr && len(outs) == 0:
		g.raw("_, err := " + g.pkgQual(resultPath) + "ToGo(" + call + ")")
		g.nl()
		g.raw("return err")
	case resErr && len(outs) == 1 && !resOpt && !g.methodConv(outs[0]):
		g.raw("return " + g.pkgQual(resultPath) + "ToGo(" + call + ")")
	case resErr:
		g.raw("v, err := " + g.pkgQual(resultPath) + "ToGo(" + call + ")")
		g.nl()
		// On the Err path `v` is the zero payload, so every Option
		// inside it is a nil interface — `option.GetOrElse` would
		// panic before `err` is returned. Emit the zero results
		// under an err guard first.
		if resOpt || g.hasOptionElem(outs) {
			g.raw("if err != nil {")
			g.nl()
			g.raw("return " + g.boundaryZeros(outs, resOpt) + ", err")
			g.nl()
			g.raw("}")
			g.nl()
		}
		g.raw("return " + g.boundaryResults(outs, resOpt, resErr) + ", err")
	case len(outs) == 1:
		o := outs[0]
		switch {
		case g.listElem(o) != nil:
			g.raw("return append([]" + g.exprString(g.goType(g.listElem(o))) + "{}, " + call + "...)")
		case g.methodBuiltin(o, types.Int, "Int"):
			g.raw("return int(" + call + ")")
		case g.methodBuiltin(o, types.Uint, "Uint"):
			g.raw("return uint(" + call + ")")
		default:
			g.raw("return " + call)
		}
	case len(outs) > 1:
		g.raw("v := " + call)
		g.nl()
		g.raw("return " + g.boundaryResults(outs, false, false))
	default:
		g.raw(call)
	}
	g.nl()
	g.close()
	g.nl()
}

// methodBuiltin reports whether t is the unshadowed builtin machine
// spelling a method boundary rewrites. A file-local declaration of
// the same name is nominal and must keep its declared Go type.
func (g *gen) methodBuiltin(t, builtin types.Type, name string) bool {
	return types.Equal(types.Chase(t), builtin) && !g.localT[name]
}

// methodResult reports the method's Result unwrap shape: resErr is
// true when the residual is `Result T GoError` and resT is its Ok
// payload (Unit for an error-only signature).
func (g *gen) methodResult(res types.Type) (resT types.Type, resErr bool) {
	rc, ok := types.Chase(res).(*types.Con)
	if !ok || rc.Qual != "" || rc.Name != "Result" || len(rc.Args) != 2 || g.localT["Result"] {
		return nil, false
	}
	if !types.Equal(types.Chase(rc.Args[1]), types.GoError) || g.localT["GoError"] {
		return nil, false
	}
	return rc.Args[0], true
}

// methodConv reports whether a type needs a value conversion between
// the method's boundary spelling and the emitted inner shape —
// `List T` (`[]T` vs `list.List[T]`) and `Int`/`Uint` (`int`/`uint` vs `int64`/`uint64`).
func (g *gen) methodConv(t types.Type) bool {
	return g.listElem(t) != nil || g.methodBuiltin(t, types.Int, "Int") || g.methodBuiltin(t, types.Uint, "Uint")
}

// listElem reports the element type when t is the gom `List T`
// view — the one builtin whose emitted name (`list.List[T]`) differs
// from the boundary's raw slice `[]T` an interface method signature
// must spell.
func (g *gen) listElem(t types.Type) types.Type {
	if c, ok := types.Chase(t).(*types.Con); ok && c.Qual == "" && c.Name == "List" && len(c.Args) == 1 && !g.localT["List"] {
		return c.Args[0]
	}
	return nil
}

// optionElem reports the payload when t is `Option T` — the
// nilable-interface view a `(method-bearing interface, error)`
// result maps to (spec §8.3).
func (g *gen) optionElem(t types.Type) types.Type {
	if c, ok := types.Chase(t).(*types.Con); ok && c.Qual == "" && c.Name == "Option" && len(c.Args) == 1 && !g.localT["Option"] {
		return c.Args[0]
	}
	return nil
}

// boundaryResults renders the result values a method returns from
// an already-bound `v` — a single payload uses `v`, a Tuple payload
// spreads into `v.V0, v.V1, ...`; `List T` converts to a fresh raw
// `[]T` (copied: the returned slice may be mutated by the Go caller
// and must not alias the gom list), an Option payload unwraps
// Some→v / None→nil, and an `Option` element inside a Tuple payload
// unwraps the same way (mapSignature wraps method-bearing interface
// results in Option — internal/goimport/mapping.go).
// resErr marks a `Result _ GoError` residual: only there may a
// Tuple element be a mapped `Option` that unwraps to its nil-able
// interface — a user-declared Option in a plain Tuple keeps its
// option.Option spelling.
func (g *gen) boundaryResults(outs []types.Type, opt, resErr bool) string {
	conv := func(o types.Type, acc string) string {
		if oe := g.optionElem(o); resErr && oe != nil {
			return g.pkgQual(optionPath) + "GetOrElse(" + g.methodNilLit(oe) + ", " + acc + ")"
		}
		if el := g.listElem(o); el != nil {
			return "append([]" + g.exprString(g.goType(el)) + "{}, " + acc + "...)"
		}
		if g.methodBuiltin(o, types.Int, "Int") {
			return "int(" + acc + ")"
		}
		if g.methodBuiltin(o, types.Uint, "Uint") {
			return "uint(" + acc + ")"
		}
		return acc
	}
	if len(outs) == 1 {
		if opt {
			return g.pkgQual(optionPath) + "GetOrElse(" + g.methodNilLit(outs[0]) + ", v)"
		}
		return conv(outs[0], "v")
	}
	parts := make([]string, len(outs))
	for i, o := range outs {
		parts[i] = conv(o, "v.V"+strconv.Itoa(i))
	}
	return strings.Join(parts, ", ")
}

// boundaryZeros renders the results for the Err path, where `v`
// is the zero payload — Option pieces return their nil literal
// outright (GetOrElse would panic on a nil Option), everything
// else reads the already-zero `v`/`v.Vi` fields.
func (g *gen) boundaryZeros(outs []types.Type, opt bool) string {
	zero := func(o types.Type, acc string) string {
		if oe := g.optionElem(o); oe != nil {
			return g.methodNilLit(oe)
		}
		if el := g.listElem(o); el != nil {
			return "[]" + g.exprString(g.goType(el)) + "{}"
		}
		if g.methodBuiltin(o, types.Int, "Int") {
			return "int(" + acc + ")"
		}
		if g.methodBuiltin(o, types.Uint, "Uint") {
			return "uint(" + acc + ")"
		}
		return acc
	}
	if len(outs) == 1 {
		if opt {
			return g.methodNilLit(outs[0])
		}
		return zero(outs[0], "v")
	}
	parts := make([]string, len(outs))
	for i, o := range outs {
		parts[i] = zero(o, "v.V"+strconv.Itoa(i))
	}
	return strings.Join(parts, ", ")
}

// hasOptionElem reports whether any boundary result is an Option
// (a Tuple payload whose mapped elements wrap method-bearing
// interfaces).
func (g *gen) hasOptionElem(outs []types.Type) bool {
	for _, o := range outs {
		if g.optionElem(o) != nil {
			return true
		}
	}
	return false
}

// methodNilLit renders the nil literal of a boundary type in the
// `T(nil)` call form — e.g. `net.Conn(nil)` for an interface
// element.
func (g *gen) methodNilLit(t types.Type) string {
	return g.exprString(&ast.CallExpr{
		Fun:  g.goType(t),
		Args: []ast.Expr{ast.NewIdent("nil")},
	})
}

// exprString renders an ast expression as source — the method
// boundary helpers compose small conversions as text.
func (g *gen) exprString(e ast.Expr) string {
	var b strings.Builder
	if err := printer.Fprint(&b, g.fset, e); err != nil {
		panic(fmt.Sprintf("codegen: expr render failed: %v", err))
	}
	return b.String()
}

// methodType renders a type the way an interface method's signature
// must spell it — the boundary's raw form: `List T` is `[]T`,
// `Int` is `int`, and `Uint` is `uint` (the spelling pairs collapse
// into one gom view; the raw machine spelling is the interface-typical
// choice —
// docs/decisions/2026-11-21-go-iface-impl). Everything else keeps
// the emitted shape.
func (g *gen) methodType(t types.Type) ast.Expr {
	if el := g.listElem(t); el != nil {
		return &ast.ArrayType{Elt: g.goType(el)}
	}
	if g.methodBuiltin(t, types.Int, "Int") {
		return ast.NewIdent("int")
	}
	if g.methodBuiltin(t, types.Uint, "Uint") {
		return ast.NewIdent("uint")
	}
	return g.goType(t)
}

// methodArg wraps an inner-call argument for the boundary spelling:
// a `List T` parameter takes `[]T` at the method edge and converts
// back to `list.List[T]`; an `Int`/`Uint` parameter takes the raw
// machine type and widens to the inner 64-bit representation.
func (g *gen) methodArg(name string, t types.Type) string {
	if el := g.listElem(t); el != nil {
		// Copy the caller's slice: a `List` captured by the gom
		// body must not alias a buffer the Go caller may mutate
		// or reuse after the call.
		return g.pkgQual(listPath) + "List[" + g.exprString(g.goType(el)) + "](append([]" + g.exprString(g.goType(el)) + "{}, " + name + "...))"
	}
	if g.methodBuiltin(t, types.Int, "Int") {
		return "int64(" + name + ")"
	}
	if g.methodBuiltin(t, types.Uint, "Uint") {
		return "uint64(" + name + ")"
	}
	return name
}

// externFnWitness emits the compile-time backing check for an
// `@extern fn`. The assignment is unused but type-checked by Go: a
// missing backing or a signature drift fails `go build` / `go test`
// even when no Gom caller exists. Polymorphic declarations need a
// generated generic function because Go has no generic package-level
// variable; inside it the backing instantiates against the witness's
// rigid type parameters.
func (g *gen) externFnWitness(d *core.FuncDecl) {
	if d.Fn == nil || d.Fn.Sig == nil {
		return
	}
	g.externWitness(g.symName(d.Sym), g.externFnType(d), d.TypeParams, d.Sp, d.Sym.Name)
}

// externFnType renders the direct-call Go type a handwritten backing
// must have. It is the same shape funcDecl would emit for the declared
// arity: parameters use the flat repr for ≥2-arrow function slots and
// any uncovered tail of the canonical arrow chain remains the residual
// function result.
func (g *gen) externFnType(d *core.FuncDecl) ast.Expr {
	fn := d.Fn
	arity := min(len(fn.Params), len(fn.Sig.Params))
	ft := &ast.FuncType{
		Params:  &ast.FieldList{},
		Results: &ast.FieldList{List: []*ast.Field{{Type: g.goType(fn.ResidualType())}}},
	}
	for i := range arity {
		pt := fn.Sig.Params[i].Type
		var typ ast.Expr
		if flatArity(pt) >= 2 {
			typ = g.flatFuncType(pt)
		} else {
			typ = g.goType(pt)
		}
		ft.Params.List = append(ft.Params.List, &ast.Field{Type: typ})
	}
	return ft
}

// externLetWitness emits the backing assignment witness of a
// non-embed `@extern let`. Function-typed lets keep the canonical
// value representation — unlike an `fn` declaration there is no
// declared-arity boundary.
func (g *gen) externLetWitness(d *core.VarDecl) {
	g.externWitness(g.symName(d.Sym), g.goType(d.Typ), sortedFreeVars(d.Typ), d.Sp, d.Sym.Name)
}

func (g *gen) externWitness(backing string, typ ast.Expr, tparams []*types.Var, sp diag.Span, gomName string) {
	if len(tparams) == 0 {
		g.line(sp)
		g.raw("var _ ")
		g.typ(typ)
		g.raw(" = " + backing)
		g.nl()
		g.nl()
		return
	}
	name := g.fresh("gomExternWitness" + exportName(backing))
	g.recordEmit(emitRecord{kind: emitInternal, gomName: gomName + " backing witness",
		name: name, base: name, sp: sp})
	g.line(sp)
	g.raw("func " + name)
	g.typeParams(tparams)
	g.raw("()")
	g.open()
	g.raw("var _ ")
	g.typ(typ)
	g.raw(" = " + backing)
	g.nl()
	g.close()
	g.nl()
}

func sortedFreeVars(t types.Type) []*types.Var {
	free := types.FreeVars(t)
	ids := make([]int, 0, len(free))
	for id := range free {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	out := make([]*types.Var, len(ids))
	for i, id := range ids {
		out[i] = free[id]
	}
	return out
}

// varDecl emits `var name T = init`. A statement-level initializer
// is wrapped in the single sanctioned IIFE
// `func() T { ... }()` (decl.go VarDecl).
func (g *gen) varDecl(d *core.VarDecl) {
	if d.Extern {
		// `@extern let` — the Go variable is hand-written, so
		// only its backing witness emits, unless //gom:embed
		// patterns ask codegen to generate the variable itself
		// (spec section 8.10).
		if len(d.Embed) == 0 {
			g.externLetWitness(d)
			return
		}
		g.line(d.Sp)
		for _, p := range d.Embed {
			g.raw("//go:embed " + p)
			g.nl()
		}
		g.needBlankEmbed = true
		g.raw("var " + g.symName(d.Sym) + " ")
		g.typ(g.goType(d.Typ))
		g.nl()
		g.nl()
		return
	}
	g.line(d.Sp)
	t := d.Body.Tail.Type()
	g.raw("var " + g.symName(d.Sym) + " ")
	g.typ(g.goType(t))
	g.raw(" = ")
	if isSimpleExpr(d.Body.Tail) && len(d.Body.Lets) == 0 {
		g.exprValue(d.Body.Tail)
		g.nl()
		return
	}
	g.raw("func() ")
	g.resultSig(t, d.Body)
	g.open()
	g.body(d.Body, ret)
	g.closeInline()
	g.raw("()")
	g.nl()
	g.nl()
}

// testDecl emits `func TestX(t *testing.T) { ... }` into the test
// half and returns the emitted name — File records it on
// Output.Tests so `gom test` can map `go test -json` events back to
// the `test "Name"` declaration (docs/design.md section 4.8). A
// `Result Unit e` body binds its result and asserts Ok; a Unit body
// is discarded (decl.go TestDecl, spec section 12).
func (g *gen) testDecl(d *core.TestDecl) string {
	name := g.testName(d.Name, d.Sp)
	g.line(d.Sp)
	g.raw("func " + name + "(t *" + g.pkgQual("testing") + "T)")
	g.open()
	savedT := g.testFn
	savedTestName := g.testDeclName
	savedTName := g.testTName
	g.testFn = d.Fn
	g.testDeclName = d.Name
	g.testTName = "t"
	res := d.Fn.ResidualType()
	if isBuiltinResultCon(res, g.localT) {
		r := g.fresh("r")
		g.raw("var " + r + " ")
		g.typ(g.goType(res))
		g.nl()
		// g.body, not g.funcBody: TailLoop only matters when a fn
		// is a TailCall target, and a self-tail call must target the
		// innermost enclosing *FuncDecl* fn — a test body never is
		// one (validator's tailCall rule), so d.Fn.TailLoop cannot
		// be set here.
		g.body(d.Fn.Body, assign(r))
		g.line(d.Sp)
		g.raw(g.pkgQual(resultPath) + "AssertOk(t, " + r + ")")
		g.nl()
	} else {
		g.funcBody(d.Fn, discard)
	}
	g.testFn = savedT
	g.testDeclName = savedTestName
	g.testTName = savedTName
	g.close()
	g.nl()
	return name
}

// testName deduplicates generated test function names — repeated or
// empty test names get a number suffix (spec section 12's renaming
// note). A test name a sibling file of the package unit also
// declares (f.Unit.Tests names the same base) takes the file's
// fnv32a tag instead — `TestX_a1b2c3d4` — the same convention the
// lowering temps use, so two files' `test "x"` can never emit the
// same `func TestX` into the shared Go package.
func (g *gen) testName(name string, sp diag.Span) string {
	base := testFuncName(name)
	// A sibling's deduplicated suffix can land on this file's base
	// too: `test "x2"` emits TestX2, the same name a sibling's
	// repeated `test "x"` produces. Strip the numeric tail and
	// treat it as a sibling collision — the file tag dedups it.
	if strip := strings.TrimRight(base, "0123456789"); g.testCollide[base] ||
		(strip != base && g.testCollide[strip]) {
		base = base + "_" + g.testTag
	}
	// Find the first name in the dedup chain a non-test claimant
	// owns — a decl stealing the base OR a suffixed slot the test
	// would have landed on.
	taken := ""
	var owner emitRecord
	scan := func(n string) {
		if taken != "" {
			return
		}
		if o, ok := g.emitOwner[n]; ok && o.kind != emitTest {
			taken, owner = n, o
		}
	}
	scan(base)
	cand := base
	for i := 2; g.used[cand]; i++ {
		scan(cand)
		cand = base + fmt.Sprint(i)
	}
	// A numeric suffix is expected when a same-named test claimed
	// the base first (the renaming rule above); it is a collision
	// worth warning about only when a non-test claimant owns the
	// taken name — a decl stealing TestX moves `test "x"` to
	// TestX2, a decl stealing TestX2 moves it to TestX3, both
	// names the user cannot predict from the declaration.
	if taken != "" {
		g.emitDiags = append(g.emitDiags,
			diag.Warning(codeEmitNameEvict,
				"generated Go name "+q(taken)+" is taken by "+
					q(owner.gomName)+" — test "+q(name)+" emits "+q(cand)).
				At(sp).
				Set("emitted", cand).
				Set("base", base).
				Set("taken_by", owner.gomName))
	}
	g.recordEmit(emitRecord{kind: emitTest, gomName: name,
		name: cand, base: base, sp: sp})
	g.used[cand] = true
	return cand
}

// typeDecl emits the Go declaration(s) of a type body. TAbstract
// emits nothing.
func (g *gen) typeDecl(d *core.TypeDecl) {
	switch b := d.Body.(type) {
	case *core.TSum:
		g.tsum(d, b)
	case *core.TRecord:
		g.trecord(d, b)
	case *core.TAlias:
		g.talias(d, b)
	case *core.TAbstract:
		// no Go representation of its own
	default:
		panic("unreachable")
	}
}

// typeParams renders `[A any, B any]` — or nothing when the
// declaration is monomorphic — and returns the parameter names for
// use inside the declaration.
func (g *gen) typeParams(tparams []*types.Var) []string {
	if len(tparams) == 0 {
		return nil
	}
	names := make([]string, len(tparams))
	for i, v := range tparams {
		names[i] = typeParamName(v.Name, v.ID)
	}
	g.raw("[")
	g.raw(strings.Join(names, ", "))
	g.raw(" any]")
	return names
}

// showTypeInstantiation renders `Name[any, ...]` for runtime show
// metadata registration. The instantiation arguments never matter —
// registration keys strip them — but Go requires a generic type to be
// instantiated before reflect.TypeOf can name it.
func showTypeInstantiation(tname string, tparams []*types.Var) string {
	if len(tparams) == 0 {
		return tname
	}
	args := make([]string, len(tparams))
	for i := range args {
		args[i] = "any"
	}
	return tname + "[" + strings.Join(args, ", ") + "]"
}

func quoteStrings(xs []string) string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = strconv.Quote(x)
	}
	return strings.Join(out, ", ")
}

func showInitName(tname string) string { return "gomShowInit_" + tname }

func (g *gen) showRecordRegistrationExprs(d *core.TypeDecl, b *core.TRecord) []string {
	fields := make([]string, len(b.Fields))
	for i, f := range b.Fields {
		fields[i] = f.Name
	}
	typeExpr := showTypeInstantiation(g.typeName(d.Sym), d.TypeParams)
	args := ""
	if len(fields) > 0 {
		args = ", " + quoteStrings(fields)
	}
	out := []string{g.pkgQual(rtPath) + "RegisterShowRecord(" + g.pkgQual(rtPath) + "TypeOf[" + typeExpr + "](), " + strconv.FormatBool(b.Defined) + args + ")"}
	if b.Defined && len(b.Fields) == 1 && len(types.FreeVars(b.Fields[0].Type)) == 0 {
		unwrap := g.exprString(g.goType(b.Fields[0].Type))
		out = append(out, g.pkgQual(rtPath)+"RegisterShowUnwrap("+g.pkgQual(rtPath)+"TypeOf["+typeExpr+"](), "+g.pkgQual(rtPath)+"TypeOf["+unwrap+"]())")
	}
	return out
}

func (g *gen) showVariantRegistrationExpr(d *core.TypeDecl, v *core.TVariant) string {
	fields := make([]string, len(v.Fields))
	for i, f := range v.Fields {
		fields[i] = f.Name
	}
	vname := g.variantNames[v.Sym]
	if vname == "" {
		vname = g.typeName(d.Sym) + "_" + exportName(v.Sym.Name)
	}
	typeExpr := showTypeInstantiation(vname, d.TypeParams)
	args := ""
	if len(fields) > 0 {
		args = ", " + quoteStrings(fields)
	}
	return g.pkgQual(rtPath) + "RegisterShowVariant(" + g.pkgQual(rtPath) + "TypeOf[" + typeExpr + "](), " + strconv.Quote(v.Sym.Name) + args + ")"
}

// adtFieldSchema renders the compiler-facing payload shape of one
// variant slot. Positional slots are the zero struct literal.
func adtFieldSchema(f *core.TField) string {
	if f.Name != "" {
		return "{Name: " + strconv.Quote(f.Name) + "}"
	}
	if f.Label != "" {
		return "{Label: " + strconv.Quote(f.Label) + "}"
	}
	return "{}"
}

// adtConstructorClosure renders the concrete construction closure for
// a monomorphic variant. Generic schema registrations leave Construct
// nil; instantiations are registered separately from use sites.
func (g *gen) adtConstructorClosure(v *core.TVariant, vtype string) string {
	return g.adtConstructionClosure(vtype, v.Fields)
}

// adtConstructionClosure renders one metadata construction closure.
// Payload-carrying constructors use a multiline composite literal so a
// wide variant does not become a several-kilobyte generated line.
func (g *gen) adtConstructionClosure(vtype string, fields []core.TField) string {
	if len(fields) == 0 {
		return "func(args ...any) any { return " + vtype + "{} }"
	}
	var b strings.Builder
	b.WriteString("func(args ...any) any {\nreturn ")
	b.WriteString(vtype)
	b.WriteString("{\n")
	for i := range fields {
		f := &fields[i]
		b.WriteString(g.tfieldName(f))
		b.WriteString(": args[")
		b.WriteString(itoa(i))
		b.WriteString("].(")
		b.WriteString(g.exprString(g.goType(f.Type)))
		b.WriteString("),\n")
	}
	b.WriteString("}\n}")
	return b.String()
}

// adtSchemaRegistrationExpr renders runtime ADT metadata registration
// for one sum type. The `[any]` instantiation of a generic type is a
// schema only: Go reflection cannot instantiate unknown type arguments,
// so constructor closures for generics arrive per concrete use.
func (g *gen) adtSchemaRegistrationExpr(d *core.TypeDecl, b *core.TSum) string {
	ownerExpr := showTypeInstantiation(g.typeName(d.Sym), d.TypeParams)
	variants := make([]string, 0, len(b.Variants))
	for i := range b.Variants {
		v := &b.Variants[i]
		if v.Sym == nil {
			continue
		}
		vname := g.variantNames[v.Sym]
		if vname == "" {
			vname = g.typeName(d.Sym) + "_" + exportName(v.Sym.Name)
		}
		typeExpr := showTypeInstantiation(vname, d.TypeParams)
		var sb strings.Builder
		sb.WriteString(g.pkgQual(rtPath) + "ADTVariantSchema{\n")
		sb.WriteString("Name: " + strconv.Quote(v.Sym.Name) + ",\n")
		sb.WriteString("Type: " + g.pkgQual(rtPath) + "TypeOf[" + typeExpr + "](),\n")
		if len(v.Fields) > 0 {
			fields := make([]string, len(v.Fields))
			for j := range v.Fields {
				fields[j] = adtFieldSchema(&v.Fields[j])
			}
			sb.WriteString("Fields: []" + g.pkgQual(rtPath) + "ADTFieldSchema{\n")
			sb.WriteString(strings.Join(fields, ",\n"))
			sb.WriteString(",\n},\n")
		}
		if len(d.TypeParams) == 0 {
			sb.WriteString("Construct: " + g.adtConstructorClosure(v, typeExpr) + ",\n")
		}
		sb.WriteString("}")
		variants = append(variants, sb.String())
	}
	var out strings.Builder
	out.WriteString(g.pkgQual(rtPath) + "RegisterADT(\n")
	out.WriteString(g.pkgQual(rtPath) + "TypeOf[" + ownerExpr + "](),\n")
	out.WriteString(itoa(len(d.TypeParams)))
	if len(variants) > 0 {
		out.WriteString(",\n")
		out.WriteString(strings.Join(variants, ",\n"))
		out.WriteString(",\n")
	} else {
		out.WriteString(",\n")
	}
	out.WriteString(")")
	return out.String()
}

// showInit emits one runtime registration function per type. A generic
// display helper calls the unit's functions before rendering. The
// function references no package-level variable, so the call adds no
// artificial package initialization ordering; an initializer-time call
// still registers metadata first.
func (g *gen) showInit(d *core.TypeDecl, exprs []string) {
	name := showInitName(g.typeName(d.Sym))
	g.raw("func " + name + "() {")
	g.nl()
	for _, expr := range exprs {
		g.raw("_ = " + expr)
		g.nl()
	}
	g.raw("}")
	g.nl()
	g.nl()
	// Imported packages must have their metadata before importers run:
	// package initialization calls registration too. The function itself
	// references no package-level state, so generic display helpers can
	// call it without adding user-visible initialization dependencies.
	g.raw("var _ = func() bool { " + name + "(); return true }()")
	g.nl()
	g.nl()
}

// tsum emits the P0-1 sealed-interface ADT: the interface with the
// unexported marker, one struct per variant, and each variant's
// marker method. Generic ADTs keep the type parameters on every
// variant and the marker signature mentions them — the fix for
// phantom-parameter inference (P0-1's `isOption() A` form).
func (g *gen) tsum(d *core.TypeDecl, b *core.TSum) {
	g.line(d.Sp)
	tname := g.typeName(d.Sym)
	names := g.tparamNames(d.TypeParams)

	// type Name[A, B] interface{ isName() (A, B) }
	g.raw("type " + tname)
	g.typeParams(d.TypeParams)
	g.raw(" interface{ " + markerName(tname) + "()")
	if len(names) > 0 {
		if len(names) == 1 {
			g.raw(" " + names[0])
		} else {
			g.raw(" (" + strings.Join(names, ", ") + ")")
		}
	}
	g.raw(" }")
	g.nl()
	g.nl()

	for i := range b.Variants {
		v := &b.Variants[i]
		if v.Sym == nil {
			continue
		}
		vname := g.variantNames[v.Sym]
		if vname == "" {
			vname = tname + "_" + exportName(v.Sym.Name)
		}
		g.line(v.Sp)

		// type Name_Ctor[A] struct { fields }
		g.raw("type " + vname)
		g.typeParams(d.TypeParams)
		if len(v.Fields) == 0 {
			g.raw(" struct{}")
			g.nl()
		} else {
			g.raw(" struct")
			g.open()
			for j := range v.Fields {
				f := &v.Fields[j]
				g.line(f.Sp)
				g.raw(g.tfieldName(f) + " ")
				g.typ(g.goType(f.Type))
				g.nl()
			}
			g.close()
		}

		// func (Name_Ctor[A]) isName() (A, B) { return zero vals }
		g.raw("func (" + vname)
		if len(names) > 0 {
			g.raw("[" + strings.Join(names, ", ") + "]")
		}
		g.raw(") " + markerName(tname) + "()")
		if len(names) == 0 {
			g.raw(" {}")
			g.nl()
			g.nl()
			continue
		}
		if len(names) == 1 {
			g.raw(" " + names[0])
		} else {
			g.raw(" (" + strings.Join(names, ", ") + ")")
		}
		g.open()
		zeros := make([]string, len(names))
		for j, n := range names {
			zeros[j] = "z" + itoa(j)
			g.raw("var " + zeros[j] + " " + n)
			g.nl()
		}
		g.raw("return " + strings.Join(zeros, ", "))
		g.nl()
		g.close()
		g.nl()
	}

	var exprs []string
	for i := range b.Variants {
		if b.Variants[i].Sym != nil {
			exprs = append(exprs, g.showVariantRegistrationExpr(d, &b.Variants[i]))
		}
	}
	exprs = append(exprs, g.adtSchemaRegistrationExpr(d, b))
	g.showInit(d, exprs)
}

// funcUsesRuntimeShow reports whether a function body contains a
// display/snapshot/assertion recipe that can land on rt.ShowRuntime.
// Only those calls read the metadata registry; other generic functions
// need no initialization dependency edge.
func funcUsesRuntimeShow(fn *core.Func) bool {
	return fn != nil && bodyUsesRuntimeShow(fn.Body)
}

func bodyUsesRuntimeShow(b *core.Body) bool {
	if b == nil {
		return false
	}
	for _, l := range b.Lets {
		if exprUsesRuntimeShow(l.X) {
			return true
		}
	}
	return exprUsesRuntimeShow(b.Tail)
}

func exprUsesRuntimeShow(e core.Expr) bool {
	switch e := e.(type) {
	case *core.CallBuiltin:
		switch e.Sym.Name {
		case "display", "snapshot", "assert_eq":
			return showPlanUsesRuntime(e.Show)
		}
		return false
	case *core.Closure:
		return funcUsesRuntimeShow(e.Fn)
	case *core.GoFunc:
		for _, in := range e.In {
			if exprUsesRuntimeShow(in) {
				return true
			}
		}
		return false
	case *core.Uncurry:
		return exprUsesRuntimeShow(e.X)
	case *core.If:
		return bodyUsesRuntimeShow(e.Then) || bodyUsesRuntimeShow(e.Else)
	case *core.Match:
		return dtreeUsesRuntimeShow(e.Tree)
	case *core.SelectExpr:
		for _, a := range e.Arms {
			if selArmUsesRuntimeShow(a) {
				return true
			}
		}
		return false
	case *core.Spawn:
		return bodyUsesRuntimeShow(e.Body)
	case *core.ForRange:
		return bodyUsesRuntimeShow(e.Body)
	case *core.Var, *core.Lit, *core.FuncRef, *core.CtorRef,
		*core.GoFuncRef, *core.FieldGet, *core.CallDirect, *core.CallFunc,
		*core.CallGo, *core.CtorApp, *core.Unary, *core.Binary, *core.Equal,
		*core.FieldSet, *core.Defer, *core.TupleNew, *core.ListNew,
		*core.RecordNew, *core.RecordUpdate, *core.TailCall,
		*core.EscapeResult, *core.EscapeCall, *core.ResultFromGo,
		*core.OptionFromGo, *core.TupleFromGo, *core.ErrorFromGo,
		*core.Conv, *core.TryAs:
		return false
	default:
		panic("unreachable")
	}
}

func showPlanUsesRuntime(p *core.ShowPlan) bool {
	if p == nil {
		return false
	}
	if p.Kind == core.ShowRuntime {
		return true
	}
	for _, q := range []*core.ShowPlan{p.Elem} {
		if showPlanUsesRuntime(q) {
			return true
		}
	}
	for _, q := range p.Elems {
		if showPlanUsesRuntime(q) {
			return true
		}
	}
	for _, f := range p.Fields {
		if showPlanUsesRuntime(f.Plan) {
			return true
		}
	}
	for _, v := range p.Variants {
		for _, f := range v.Fields {
			if showPlanUsesRuntime(f.Plan) {
				return true
			}
		}
	}
	return false
}

func selArmUsesRuntimeShow(a core.SelArm) bool {
	switch a := a.(type) {
	case *core.SelRecv:
		return bodyUsesRuntimeShow(a.Body)
	case *core.SelSend:
		return bodyUsesRuntimeShow(a.Body)
	case *core.SelDefault:
		return bodyUsesRuntimeShow(a.Body)
	default:
		panic("unreachable")
	}
}

func dtreeUsesRuntimeShow(t core.DTree) bool {
	switch t := t.(type) {
	case *core.DLeaf:
		return bodyUsesRuntimeShow(t.Body)
	case *core.DGuard:
		return dtreeUsesRuntimeShow(t.Then) || dtreeUsesRuntimeShow(t.Else)
	case *core.DSwitch:
		for _, c := range t.Cases {
			if bodyUsesRuntimeShow(c.Body) {
				return true
			}
		}
		return t.Default != nil && dtreeUsesRuntimeShow(t.Default)
	case *core.DPanic:
		return false
	default:
		panic("unreachable")
	}
}

// tparamNames renders the declared type parameters' names without
// emitting — the shared helper of tsum's interface, structs and
// marker methods.
func (g *gen) tparamNames(tparams []*types.Var) []string {
	names := make([]string, len(tparams))
	for i, v := range tparams {
		names[i] = typeParamName(v.Name, v.ID)
	}
	return names
}

// markerName is the sealing method name: `is` + the Go type name.
func markerName(tname string) string { return "is" + tname }

// trecord emits `type Name[A any] struct { F T; ... }` — the record
// representation (P0-1's plain struct). A one-field record emits as
// the Go defined type `type Name[A] F` instead — the Gom-side newtype
// spelling, so `x.value` unwraps as `F(x)` and `{value = v}`
// constructs as `Name(v)`.
func (g *gen) trecord(d *core.TypeDecl, b *core.TRecord) {
	g.line(d.Sp)
	g.raw("type " + g.typeName(d.Sym))
	g.typeParams(d.TypeParams)
	if len(b.Fields) == 0 {
		g.raw(" struct{}")
		g.nl()
		g.nl()
		g.showInit(d, g.showRecordRegistrationExprs(d, b))
		return
	}
	if b.Defined {
		// One-field record — the Gom-side newtype spelling: the Go
		// defined type `type X F`. Lower set Defined via
		// check.DefinedField; the bare-parameter fallback (`type
		// X[A any] A` is illegal Go) stays a struct.
		g.raw(" ")
		g.typ(g.goType(b.Fields[0].Type))
		g.nl()
		g.nl()
		g.showInit(d, g.showRecordRegistrationExprs(d, b))
		return
	}
	g.raw(" struct")
	g.open()
	for i := range b.Fields {
		f := &b.Fields[i]
		g.line(f.Sp)
		g.raw(g.tfieldName(f) + " ")
		g.typ(g.goType(f.Type))
		if f.Tag != "" {
			// Verbatim struct tag — `Name T `json:"name"``.
			g.raw(" `" + f.Tag + "`")
		}
		g.nl()
	}
	g.close()
	g.nl()
	g.showInit(d, g.showRecordRegistrationExprs(d, b))
}

// talias emits `type Name[A] = T` — the transparent alias: a Gom
// alias introduces a new name, not a new type, matching Go's `=`.
func (g *gen) talias(d *core.TypeDecl, b *core.TAlias) {
	g.line(d.Sp)
	g.raw("type " + g.typeName(d.Sym))
	g.typeParams(d.TypeParams)
	g.raw(" = ")
	g.typ(g.goType(b.Type))
	g.nl()
	g.nl()
}

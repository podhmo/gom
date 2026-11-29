package resolve

import (
	"fmt"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/syntax"
)

// Diagnostics emitted by the resolver. All codes come from the
// registered table in internal/diag (category 02, name resolution):
//
//	E0201 undefined name          — bare names, members, constructors,
//	                              type names, and wrong-kind uses that
//	                              have no legitimate reading (a module
//	                              in value position among them)
//	E0202 duplicate definition    — same scope, same name
//	E0203 cannot resolve import   — the Loader failed or is absent
//	E0802 @test referenced from non-test code
//
// The "namespace" data key classifies what the name was expected to
// be: "value", "type", "typevar", "module", "member", "constructor",
// or "field".

// undefinedTerm reports a term-level name with no binding in scope.
func (r *resolver) undefinedTerm(id *syntax.Ident, sc *scope) {
	d := diag.Error("E0201", fmt.Sprintf("undefined name `%s`", id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("namespace", "value")
	d = addValueTypoCandidates(d, sc, id.Name, r.inTest)
	r.diags.Add(d)
}

// undefinedType reports a type-level name with no binding in scope.
func (r *resolver) undefinedType(id *syntax.Ident) {
	r.diags.Add(diag.Error("E0201", fmt.Sprintf("undefined type `%s`", id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("namespace", "type"))
}

// undefinedTypeVar reports a type variable that is not bound by the
// enclosing signature or declaration — used where implicit binding is
// not allowed (type declaration bodies).
func (r *resolver) undefinedTypeVar(id *syntax.Ident) {
	r.diags.Add(diag.Error("E0201", fmt.Sprintf("undefined type variable `%s`", id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("namespace", "typevar"))
}

// undefinedCtor reports a pattern-position constructor name that does
// not resolve to any constructor.
func (r *resolver) undefinedCtor(id *syntax.Ident) {
	r.diags.Add(diag.Error("E0201", fmt.Sprintf("undefined constructor `%s`", id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("namespace", "constructor"))
}

// undefinedQual reports `q.x` where the qualifier q names nothing —
// it would have to be a package or a type.
func (r *resolver) undefinedQual(id *syntax.Ident, sc *scope) {
	d := diag.Error("E0201", fmt.Sprintf("undefined name `%s`", id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("namespace", "module")
	d = addImportableModuleCandidates(d, r.cfg.ImportableModules, id.Name, sc.lookupTerm, r.moduleImported, r.importFixFor)
	r.diags.Add(d)
}

// undefinedMember reports `mod.name` where mod is a loaded module
// that has no such member.
func (r *resolver) undefinedMember(mod *Symbol, id *syntax.Ident, table map[string]*Symbol, builtin bool, use memberUse, namespaceHop bool) {
	r.undefinedMemberCtor(mod, id, table, nil, builtin, use, namespaceHop)
}

func (r *resolver) undefinedMemberCtor(mod *Symbol, id *syntax.Ident, table, ctors map[string]*Symbol, builtin bool, use memberUse, namespaceHop bool) {
	d := diag.Error("E0201", fmt.Sprintf("`%s` has no member `%s`", mod.Name, id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("in", mod.Name).
		Set("namespace", "member")
	if builtin {
		if stdlibModules[mod.Name] {
			// A member table exists in the toolchain — its absence
			// here means the caller did not wire the standard
			// library into this compile, not that it is
			// unimplemented.
			d = d.AddNote(fmt.Sprintf("builtin module `%s` is part of the standard library "+
				"but this compile was not given its member table — "+
				"wire it through internal/stdlib's Apply", mod.Name))
		} else {
			d = d.AddNote(fmt.Sprintf("builtin module `%s` exposes no members yet — "+
				"its standard library is not implemented", mod.Name))
		}
	}
	if ctors != nil {
		d = addCombinedMemberCtorTypoCandidates(d, table, ctors, id.Name, use, namespaceHop)
	} else {
		d = addMemberTypoCandidates(d, table, id.Name, use, namespaceHop)
	}
	r.diags.Add(d)
}

// notModule reports a qualifier (`pkg.name` or `pkg.Type`) that
// resolves to something other than a module.
func (r *resolver) notModule(id *syntax.Ident, sym *Symbol) {
	r.diags.Add(diag.Error("E0201", fmt.Sprintf("`%s` is not a package", id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("namespace", "module").
		Set("resolved_kind", sym.Kind.String()))
}

// notValue reports a term-position name that resolves to a namespace
// rather than a value — a module used as an expression (`{fmt}`) or
// as a callee (`fmt ()`). Without it the name passes check untyped
// and lowering reports an internal contract gap (E0901).
func (r *resolver) notValue(id *syntax.Ident, sym *Symbol) {
	r.diags.Add(diag.Error("E0201", fmt.Sprintf("`%s` is a %s, not a value", id.Name, sym.Kind)).
		At(id.Sp).
		Set("name", id.Name).
		Set("namespace", "value").
		Set("resolved_kind", sym.Kind.String()))
}

// notCtor reports a constructor-pattern head that resolves to a
// non-constructor symbol.
func (r *resolver) notCtor(id *syntax.Ident, sym *Symbol) {
	r.diags.Add(diag.Error("E0201", fmt.Sprintf("`%s` is not a constructor", id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("namespace", "constructor").
		Set("resolved_kind", sym.Kind.String()))
}

// noSuchCtor reports `T.C` where T is a type that has no constructor
// named C. A Go type can never have one — Gom constructors are a
// Gom declaration — so the message says what the type is, not just
// that the name missed. A `Go`-namespace type (`Go.Map`) has no
// constructors either but *does* have an operation member table —
// the miss is a member miss, diagnosed as one.
func (r *resolver) noSuchCtor(tsym *Symbol, id *syntax.Ident, use memberUse) {
	if tsym.IsGo {
		r.diags.Add(diag.Error("E0201", fmt.Sprintf("Go type `%s` has no constructor `%s` — Go types cannot declare Gom constructors", tsym.Name, id.Name)).
			At(id.Sp).
			Set("name", id.Name).
			Set("in", tsym.Name).
			Set("namespace", "constructor"))
		return
	}
	if tsym.Package == "Go" {
		qual := "Go." + tsym.Name
		d := diag.Error("E0201", fmt.Sprintf("`%s` has no member `%s`", qual, id.Name)).
			At(id.Sp).
			Set("name", id.Name).
			Set("in", qual).
			Set("namespace", "member")
		d = addMemberTypoCandidates(d, r.ctorTable(tsym), id.Name, use, false)
		if goTypeModules[tsym.Name] && r.cfg.Modules[qual] == nil {
			// The ops table exists in the toolchain — its
			// absence means the caller did not wire the
			// standard library into this compile.
			d = d.AddNote(fmt.Sprintf("`%s` operations are part of the standard library "+
				"but this compile was not given its member table — "+
				"wire it through internal/stdlib's Apply", qual))
		}
		r.diags.Add(d)
		return
	}
	d := diag.Error("E0201", fmt.Sprintf("`%s` has no constructor `%s`", tsym.Name, id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("in", tsym.Name).
		Set("namespace", "constructor")
	d = addMemberTypoCandidates(d, r.ctorTable(tsym), id.Name, use, false)
	r.diags.Add(d)
}

// emitClash reports `mod.sel` where the member's generated Go name
// another member of the same package claims — `lib.foo` compiles to
// `lib.Foo`, which names the other member in the generated package.
// The declaring package diagnoses the same collision as E0607
// through iface.Check; the .gomi loader marks it on the member
// (EmitClash) so an importer reports it at the reference instead of
// silently emitting the wrong name.
func (r *resolver) emitClash(mod *Symbol, member *Symbol, id *syntax.Ident) {
	r.diags.Add(diag.Error("E0607",
		fmt.Sprintf("member `%s` emits Go name `%s`, which member `%s` of `%s` already claims",
			member.Name, member.EmitClash, member.EmitClash, mod.Name)).
		At(id.Sp).
		Set("member", member.Name).
		Set("collides_with", member.EmitClash).
		Set("emitted", member.EmitClash).
		Set("in", mod.Name).
		AddNote("the declaring package's .gomi surface may not emit two members under one Go name — rename one at the source"))
}

// noSuchField reports a `{ name = pat }` field or `~label:` argument
// that the resolved constructor does not declare.
func (r *resolver) noSuchField(ctor *Symbol, id *syntax.Ident) {
	r.diags.Add(diag.Error("E0201", fmt.Sprintf("`%s` has no field or label `%s`", ctor.Name, id.Name)).
		At(id.Sp).
		Set("name", id.Name).
		Set("in", ctor.Name).
		Set("namespace", "field"))
}

// dupDef reports a same-scope duplicate definition at id, where prev
// is the earlier binding's symbol.
func (r *resolver) dupDef(id *syntax.Ident, prev *Symbol) {
	r.dupDefName(id.Name, id, prev.DefSpan())
}

// dupDefName reports a same-scope duplicate definition when the
// offending site is not an *Ident (a Field or a whole pattern).
func (r *resolver) dupDefName(name string, site syntax.Node, firstSp diag.Span) {
	d := diag.Error("E0202", fmt.Sprintf("duplicate definition of `%s`", name)).
		At(site.Span()).
		Set("name", name)
	if firstSp.Valid() {
		d = d.Set("first_defined_at", map[string]any{
			"file":  firstSp.File,
			"start": firstSp.Start,
			"end":   firstSp.End,
		})
	}
	r.diags.Add(d)
}

// testOnlyRef reports a reference to a @test symbol from non-test
// code (spec section 11.3).
func (r *resolver) testOnlyRef(id *syntax.Ident, sym *Symbol) {
	r.diags.Add(diag.Error("E0802", fmt.Sprintf("`%s` is test-only and cannot be referenced from non-test code", id.Name)).
		At(id.Sp).
		Set("name", id.Name))
}

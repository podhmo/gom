package lower

import (
	"fmt"
	gotypes "go/types"
	"hash/fnv"
	"slices"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/staticalias"
	"github.com/podhmo/gom/internal/types"
)

// Env supplies the cross-file facts lowering cannot recover from a
// check.File alone. Every field is optional: a nil Env (or a nil
// field) makes lowering fall back to the file's own declarations and
// to heuristics derived from the Gom view of types, which is exact
// whenever the input is a self-contained checked file.
type Env struct {
	// Types answers declaration-level facts about nominal types —
	// the variant set of a sum type (needed to expand wildcard arms
	// of a match over a foreign ADT) and the field order of a record
	// type. The file's own type declarations are consulted first;
	// the oracle covers types declared in other packages.
	Types TypeOracle

	// FuncArity reports a Gom function symbol's *declared* arity —
	// the length of its parameter list — which differs from the flat
	// arity of its type when the function returns a function (an
	// arity-split declaration, P0-2). A negative or unknown answer
	// falls back to the flat arity of the reference's type, which is
	// correct for ordinary functions. File-local FuncDecls are
	// consulted automatically; the hook covers imported functions.
	FuncArity func(sym *resolve.Symbol) int

	// GoSig reports a Go function or method symbol's Go-level
	// signature facts — its Go arity, variadicness and result shape —
	// which check.CallInfo does not carry. It is consulted for bare
	// references (GoFuncRef / adapter Closures) and to sharpen result
	// shapes that the Gom view of the type cannot express. The bool
	// reports whether the signature is known.
	GoSig func(sym *resolve.Symbol) (GoSig, bool)

	// GoUnderlyingSliceOrArrayPtr reports whether the named Go type
	// behind t has a slice or pointer-to-array underlying (`type B []T`
	// — sort.Float64Slice, `type P *[3]int`). It gates the `Go.conv`
	// `List`↔named composite: only those targets take `T(xs.ToSlice())`
	// (a raw `P(xs)` pointer-to-array cast would share the List's
	// backing). A plain array target keeps the raw cast — `A(xs)`
	// copies the array-length prefix itself. A named interface target
	// keeps the raw cast so the boxed dynamic type stays list.List[T].
	// Nil: never.
	GoUnderlyingSliceOrArrayPtr func(t types.Type) bool

	// GoUnderlyingKind reports the go/types basic kind of a named
	// Go type's underlying — the same oracle check uses for
	// arithmetic admission. Display uses it to render named scalar
	// underlyings at scalar precision instead of fmt's type-specific
	// String methods. Nil: named Go types stay opaque.
	GoUnderlyingKind func(t types.Type) (gotypes.BasicKind, bool)

	// FuncNOfNamed expands a method-less named Go func type's handle
	// (`*types.Go` naming `pkg.F`) to the `Go.FuncN` it reads as at
	// signature positions — the equivalence check's FuncNSource
	// gives unify. Nil: handles never expand — every call pair
	// falls back to the ordinary conversion table.
	FuncNOfNamed func(t types.Type) (types.Type, bool)

	// CollectionOfNamed expands a named Go slice/map type's handle
	// (`*types.Go` naming `sort.Float64Slice` or `net/http.Header`)
	// to the raw `Go.Slice`/`Go.Map` it is assignable with at value
	// positions — the equivalence check's CollectionSource gives
	// unify. Nil: handles never expand.
	CollectionOfNamed func(t types.Type) (types.Type, bool)

	// FuncType reports a Gom function symbol's *declared* signature —
	// the type with its own type parameters still rigid. The
	// flat-fn-param convention (docs/decisions/
	// 2026-11-18-flat-fn-params.md) is positional on the declared
	// arrow chain: call sites see the instantiated type, which may
	// substitute a function type under a type variable and so must
	// not widen a slot's flat arity. File-local FuncDecls are
	// consulted automatically; the hook covers imported functions.
	// False: the reference's (instantiated) type is the fallback.
	FuncType func(sym *resolve.Symbol) (*types.Func, bool)

	// Exported reports whether a package-level symbol is part of the
	// package's public surface — a `fn`/`let`/`type` name the package's
	// .gomi declares (spec section 5). It sets the Exported flag on
	// the Core declaration, which codegen turns into the exported or
	// package-private identifier contract. Nil: nothing is exported —
	// the package-main behavior.
	Exported func(sym *resolve.Symbol) bool

	// TypeAbstract reports whether a locally declared type's .gomi
	// declaration hides its representation (a bare `type T`). Nil:
	// no local type is interface-abstract.
	TypeAbstract func(sym *resolve.Symbol) bool

	// Siblings lists the checked declarations of the package's other
	// files — the compilation unit's sibling .gom files
	// (docs/decisions/2026-11-05-package-compilation-unit.md). Their
	// symbols resolve in the shared package scope (Package == ""), so
	// they index into the same declared-arity, thunk, type and
	// constructor tables the file's own declarations do — a sibling
	// `fn` referenced as a value adapts by its declared arity, a
	// sibling thunked `let` emits its call, and a sibling ADT's
	// payload names reach the emitted literals.
	Siblings []check.Decl

	// Lines converts byte offsets to source positions for the `|?>`
	// step name of a nameless step (a lambda): the name is rendered
	// as "file:line". Nil makes lowering fall back to a bare offset.
	Lines *diag.LineIndex

	// Tests selects `gom test` lowering (spec 11.6): `test`
	// declarations and `@test`-marked fns and lets stay in the Core
	// IR. The zero value is `gom build` mode — test-only code is
	// still type- and pattern-checked upstream, but dropped here so
	// no test code reaches the generated output.
	Tests bool

	// ArtifactPath is the generated-artifact-facing source path used
	// for helper-name file tags. Empty: the file span's diagnostic
	// path. Keeping this separate lets diagnostics preserve the user's
	// spelling while generated comparators stay invocation-independent.
	ArtifactPath string
}

// GoSig is the Go-level signature of a Go function or method symbol —
// the facts check.CallInfo does not preserve for later phases.
type GoSig struct {
	// Arity is the callee's fixed parameter count; the variadic
	// element counts once, like core.CallGo.Arity.
	Arity int
	// Variadic marks a variadic final parameter.
	Variadic bool
	// Results is the call's result shape (core.GoResults*).
	Results core.GoResults
	// Params is the Go-side view of the parameter types, len == Arity
	// (a variadic last entry keeps its `Go.Slice` shape). It differs
	// from the Gom view of the signature only where the two spell
	// differently — today only `int` → `Go.Int`. Nil means "every
	// parameter is its Gom-view type" (no argument conversions).
	Params []types.Type
	// ResTypes is the Go-side view of the result types — the raw
	// types the call binds at, in result order (the `(T, error)`
	// shape has two). Nil means "each result is its Gom-view type".
	ResTypes []types.Type
	// ResNilable reports whether result 0's Go type is a
	// method-bearing interface (`error`, `net.Error`, `io.Reader`,
	// a user interface) — a nil there is a real claim the Gom side
	// cannot observe by ordinary use. A declared non-Option
	// `Result T GoError` payload over it is the never-nil claim the
	// boundary checks (docs/decisions/
	// 2026-11-06-nilable-iface-pair-ok-payload.md). `*T`, `any`,
	// named empty interfaces, and slice/map/chan results do not
	// count: their nils are observable or inert.
	ResNilable bool
	// TypeParams is the callee's own rigid type variables in
	// declared order, parallel to the instantiation
	// `check.CallInfo.TypeArgs` records for a generic Go callee.
	// Params and ResTypes may contain these variables; lowering
	// substitutes the call's solved arguments before comparing
	// views, so the emitted `pkg.F[T1, T2]` and the conversions
	// around it agree.
	TypeParams []*types.Var
}

// Variant is one constructor of a sum type — the answer TypeOracle
// gives for a sum-typed *types.Con.
type Variant struct {
	// Sym is the constructor symbol (KindCtor).
	Sym *resolve.Symbol
	// Fields are the variant's payload slots in declaration order,
	// already instantiated at the queried type's arguments.
	Fields []check.TField
}

// TypeOracle answers the type-declaration facts lowering cannot get
// from a check.File: the constructor set of a sum type — needed to
// expand wildcard match arms over a foreign ADT — and the field order
// of a record type — needed for record literals, updates and record
// patterns. Answers carry instantiated field types.
type TypeOracle interface {
	// Variants returns the sum type's constructors in declaration
	// order, or nil when c is not a known sum type.
	Variants(c *types.Con) []Variant
	// Fields returns the record type's fields in declaration order,
	// or nil when c is not a known record type.
	Fields(c *types.Con) []check.TField
	// DefinedField reports the declared field of a one-field record
	// when it emits as the Go defined type `type X F`; ok=false for
	// multi-field records and for `type X a = {f: a}` — Go forbids a
	// bare type parameter as a defined type's underlying type, so
	// those stay structs.
	DefinedField(c *types.Con) (check.TField, bool)
}

// File lowers a fully type- and pattern-checked file into a Core IR
// file. The contract:
//
//   - every check.CallInfo is honoured as given — no re-derivation
//     from names or shapes;
//   - the output is ANF: complex operands are bound by Let in exact
//     left-to-right source order;
//   - patterns, pipes, compositions, `_` placeholders, try and |?>
//     are all gone — only Core IR nodes remain;
//   - the returned file passes core.Validate; a violation is a bug
//     in lowering (the function reports it as a diagnostic rather
//     than silently handing codegen a malformed tree).
func File(f *check.File, env *Env) (*core.File, []diag.Diagnostic) {
	l := &lowerer{
		arity:           map[*resolve.Symbol]int{},
		declTypes:       map[*resolve.Symbol]*types.Func{},
		thunks:          map[*resolve.Symbol]bool{},
		typeD:           map[string]*check.TypeDecl{},
		ctorT:           map[*resolve.Symbol]*check.TypeDecl{},
		boundSyms:       map[*resolve.Symbol]bool{},
		flat:            map[*resolve.Symbol]int{},
		flatSrc:         map[*resolve.Symbol]core.Expr{},
		aliasElems:      map[*resolve.Symbol]check.Expr{},
		aliasInit:       map[*resolve.Symbol]bool{},
		goImportAliases: map[string]string{},
	}
	if env == nil {
		env = &Env{}
	}
	l.env = env
	for _, im := range f.Imports {
		if im.IsGo && !im.Blank && im.Sym != nil {
			l.goImportAliases[im.Path] = im.Sym.Name
		}
	}

	// First pass: index declarations for oracle, arity, and thunk
	// lookup — the file's own declarations, then the unit's sibling
	// files', whose symbols resolve through the same package scope.
	for _, d := range f.Decls {
		l.indexDecl(d)
	}
	for _, d := range env.Siblings {
		l.indexDecl(d)
	}
	// The static-alias classification is shared with the
	// evaluator's initialization graph (internal/staticalias): the
	// file's own `let`s are candidates, while the local-function
	// index spans the whole unit so a sibling `fn` still roots a
	// chain.
	aliasIdx := staticalias.Classify(f.Decls, slices.Concat(f.Decls, env.Siblings))
	l.staticAliases = aliasIdx.Aliases
	l.aliasElems = aliasIdx.Elems
	l.aliasInit = aliasIdx.Init

	// Generated comparators are package-scope declarations, but each
	// file lowers independently — each mints its own — and they land
	// in a shared Go package. The names therefore carry a
	// deterministic per-file tag (fnv32a of the artifact-facing path):
	// two files may both mint a `gomEq1`, never the same
	// `gomEq1_<tag>`, and the tag does not depend on the invocation
	// spelling when the caller supplies one.
	tagPath := l.env.ArtifactPath
	if tagPath == "" {
		tagPath = f.Sp.File
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(tagPath))
	l.eqMark = fmt.Sprintf("%08x", h.Sum32())

	out := &core.File{
		Sp:           f.Sp,
		Package:      f.Package,
		PkgSp:        f.PkgSp,
		Unit:         l.unitScope(f.Package, env.Siblings),
		Tests:        env.Tests,
		TestOnlyFile: f.TestOnly,
	}
	for _, im := range f.Imports {
		out.Imports = append(out.Imports, core.Import{
			Sp: im.Sp, Path: im.Path, IsGo: im.IsGo, Sym: im.Sym, Blank: im.Blank,
		})
	}
	for _, d := range f.Decls {
		l.decl(d, out)
	}
	l.checkTailRec(out)
	l.lintQuadraticAccum(out)
	out.EqDecls = l.eqOrder
	out.ShowDecls = l.showOrder
	l.nativeScopeRuns(out)

	if errs := core.Validate(out); len(errs) > 0 {
		for _, v := range errs {
			l.diags = append(l.diags, coreViolation(v))
		}
	}
	return out, l.diags
}

// indexDecl registers one checked declaration's lookup facts: fn
// arity and thunk marking, and the type-declaration tables
// (typeD by qualified name, ctorT by variant symbol). Local and
// sibling-file declarations index identically — their symbols share
// the unit's package scope.
func (l *lowerer) indexDecl(d check.Decl) {
	switch d := d.(type) {
	case *check.FnDecl:
		l.arity[d.Sym] = len(d.Params)
		l.declTypes[d.Sym] = d.Sig
		if d.Thunk {
			l.thunks[d.Sym] = true
		}
	case *check.TypeDecl:
		l.typeD[typeKey(d.Sym)] = d
		if s, ok := d.Body.(*check.SumType); ok {
			for _, v := range s.Variants {
				l.ctorT[v.Sym] = d
			}
		}
	case *check.LetDecl, *check.TestDecl:
	default:
		panic("unreachable")
	}
}

// unitScope collects the package-scope facts a unit's sibling
// declarations contribute to Core IR validation (core.File.Unit):
// the binders of sibling `let`s are top-level vars for this file
// too, sibling type names shadow the builtins package-wide, and
// sibling fn/variant type-parameter arities check type arguments.
// Decls additionally carries each sibling value-declaration symbol
// with the export status the unit's shared .gomi oracle gives it —
// codegen claims names for the whole unit so sibling references and
// declaring files emit the same identifier. Symbols carrying
// Package (imported member decls mixed into Env.Siblings) need no
// entries — they resolve by qualification.
func (l *lowerer) unitScope(pkg string, siblings []check.Decl) *core.UnitScope {
	if len(siblings) == 0 {
		return nil
	}
	u := &core.UnitScope{
		Vars:        map[*resolve.Symbol]bool{},
		Types:       map[string]bool{},
		ShowTypes:   map[string]bool{},
		TParams:     map[*resolve.Symbol]int{},
		Sums:        map[string][]core.UnitVariant{},
		ForeignSums: map[string][]core.UnitVariant{},
		Tests:       map[string]bool{},
	}
	for _, d := range siblings {
		switch d := d.(type) {
		case *check.FnDecl:
			if d.Sym != nil {
				u.TParams[d.Sym] = len(d.TypeParams)
				if d.Sym.Package == "" {
					u.Decls = append(u.Decls, core.UnitDecl{Sym: d.Sym, Exported: l.exported(d.Sym), Entry: l.isEntryDecl(pkg, d)})
				}
			}
		case *check.TypeDecl:
			local := d.Sym != nil && d.Sym.Package == ""
			if local {
				u.Types[d.Sym.Name] = true
				u.Decls = append(u.Decls, core.UnitDecl{Sym: d.Sym, Exported: l.exported(d.Sym), Abstract: l.typeAbstract(d.Sym)})
				switch d.Body.(type) {
				case *check.RecordType, *check.SumType:
					u.ShowTypes[d.Sym.Name] = true
				case *check.AliasType, *check.AbstractType:
					// no representation metadata of their own
				default:
					panic("unreachable")
				}
			}
			if s, ok := d.Body.(*check.SumType); ok {
				for _, v := range s.Variants {
					if v.Sym != nil {
						u.TParams[v.Sym] = len(d.TypeParams)
						variant := core.UnitVariant{Sym: v.Sym, TypeParams: d.TypeParams, Fields: l.tfields(v.Fields)}
						if local {
							u.Sums[d.Sym.Name] = append(u.Sums[d.Sym.Name], variant)
						} else if d.Sym != nil && d.Sym.Package != "" {
							key := d.Sym.Package + "\x00" + d.Sym.Name
							u.ForeignSums[key] = append(u.ForeignSums[key], variant)
						}
					}
				}
			}
		case *check.LetDecl:
			for _, b := range boundVars(d.Pat) {
				if b.sym != nil && b.sym.Package == "" {
					u.Vars[b.sym] = true
					u.Decls = append(u.Decls, core.UnitDecl{Sym: b.sym, Exported: l.exported(b.sym)})
				}
			}
		case *check.TestDecl:
			// Test blocks bind no package-scope values, but the
			// emitted `func TestX` is package-scope: a sibling's
			// test name is recorded under its emitted base so this
			// file's codegen can tell a collision apart.
			u.Tests[core.TestFuncBase(d.Name)] = true
		default:
			panic("unreachable")
		}
	}
	return u
}

// isEntryPoint reports whether sym is the program entry — the rule
// codegen used to infer from the file's package and the symbol's
// name, now settled here so Core IR carries the decision. The shape
// is exactly `() -> Unit`: one parameter whose Unit value the
// pattern discards (the `()` literal or `_`), returning Unit. A
// named `(u: Unit)` binds a name the emitted `func main()` cannot
// provide, so it lowers to an ordinary Unit-parameter function like
// any other — Go then rejects its signature, which is the
// checker-side gap the entry-point problem file already records.
// Under a file-local `type Unit` the shape is never entry: that
// `Unit` is an ADT `func main()` cannot carry.
func (l *lowerer) isEntryPoint(pkg string, sym *resolve.Symbol, fn *core.Func) bool {
	if pkg != "main" || sym == nil || sym.Name != "main" {
		return false
	}
	if len(fn.Params) != 1 || !fn.Params[0].Discard ||
		!l.isUnitCon(fn.Params[0].Typ) {
		return false
	}
	return l.isUnitCon(fn.ResidualType())
}

// isEntryDecl is isEntryPoint's check-level twin for sibling
// declarations carried on UnitScope.Decls: codegen needs the same
// entry knowledge for sibling `fn main` symbols to keep the
// reserved-name escape consistent across member files. The discard
// test counts bound names — the `()` literal and `_` bind none,
// while a named `(u: Unit)` does.
func (l *lowerer) isEntryDecl(pkg string, d *check.FnDecl) bool {
	if pkg != "main" || d.Sym == nil || d.Sym.Name != "main" || d.Extern {
		return false
	}
	if len(d.Params) != 1 || len(boundVars(d.Params[0].Pat)) != 0 ||
		!l.isUnitCon(d.Params[0].Pat.Type()) {
		return false
	}
	// flatSig flattens a curried result into trailing parameters —
	// `() -> (Int -> Unit)` reads as two params returning Unit. Only
	// when the flat parameter count equals the declared one is the
	// residual a value the emitted `func main()` may produce
	// (isEntryPoint's ResidualType rule).
	sig := flatSig(d.Sig)
	if sig == nil || len(sig.Params) != len(d.Params) {
		return false
	}
	return l.isUnitCon(sig.Ret)
}

// isUnitCon reports whether t spells the *builtin* Unit — an
// unqualified `Unit` Con the file does not declare itself.
func (l *lowerer) isUnitCon(t types.Type) bool {
	c, ok := types.Chase(t).(*types.Con)
	return ok && c.Qual == "" && c.Name == "Unit" && !l.declaredT(c)
}

// lowerer is the per-file lowering context.
type lowerer struct {
	env *Env

	// goImportAliases maps an imported Go package path to the file's
	// local module name for user-facing type renderings. types.Go
	// identity keeps the full import path, which is precise but not a
	// spellable Gom type in a `Go.conv` workaround.
	goImportAliases map[string]string

	// arity maps file-local FuncDecl symbols to declared arity.
	arity map[*resolve.Symbol]int
	// thunks marks the generalized value-lets whose `() -> T`
	// declaration is a thunk (check.FnDecl.Thunk) — a reference to
	// one emits the call `x[T]()`, while a declared `fn f () -> T`
	// referenced in value position stays a FuncRef.
	thunks map[*resolve.Symbol]bool
	// staticAliases marks pure local function references whose package
	// let can use a named canonical wrapper without an initializer.
	staticAliases map[*resolve.Symbol]bool
	// aliasElems maps each static-alias binding to the initializer
	// element expression its wrapper applies — the `f` of `let g = f`
	// or the `count` of `let (again, _) = (count, 0)`.
	aliasElems map[*resolve.Symbol]check.Expr
	// aliasInit marks `let g = e` bindings whose `e` is not itself the
	// pure reference — element tracing peeled a block to reach it —
	// so the initializer must still be emitted eagerly under a hidden
	// variable or its effects would never run.
	// The three maps come from staticalias.Classify — the shared
	// classification the evaluator's init graph mirrors.
	aliasInit map[*resolve.Symbol]bool
	// typeD indexes the file's TypeDecls by qualified name key; ctorT
	// maps a locally declared variant symbol to its TypeDecl.
	typeD map[string]*check.TypeDecl
	ctorT map[*resolve.Symbol]*check.TypeDecl

	// recvShare memoizes a member receiver's binding inside one
	// call's argument lowering — the field reads a `~..` spread
	// expands to share one checked Recv node, and it must evaluate
	// once. nil outside argAtoms.
	recvShare map[check.Expr]core.Atom

	tmpSeq int

	// builtins interns symbols lowering synthesises (builtin
	// constructors for generated patterns, builtin calls) so one
	// lowering run emits a single symbol object per (kind, name).
	builtins map[symKey]*resolve.Symbol

	// boundSyms tracks checker symbols already bound once in this
	// file — a second bind under an active substitution is a
	// duplicated arm body (or-pattern, wildcard expansion, guard
	// continuation) and needs a fresh binder.
	boundSyms map[*resolve.Symbol]bool

	// flat records the flat-repr parameters of the FuncDecl body
	// currently lowering — bound symbol → arity (≥2) — for the
	// flat-fn-param convention (flat.go): calls fuse to a single
	// `f(a, b, ...)` and value positions eta-wrap to canonical.
	flat map[*resolve.Symbol]int

	// flatSrc records the canonical source an Uncurry-bound flat
	// temp adapts — partial applications step the source one
	// argument at a time so the callee's per-chunk lets keep the
	// canonical eager semantics, and value positions reuse the
	// canonical value instead of eta-wrapping the flat one.
	flatSrc map[*resolve.Symbol]core.Expr

	// declTypes records each same-file FuncDecl's declared
	// signature (its own type parameters still rigid) for
	// declParamTypes — the flat-slot convention reads the declared
	// arrow chain, not the call site's instantiation.
	declTypes map[*resolve.Symbol]*types.Func

	// fnStack is the stack of enclosing function boundaries — the
	// innermost is the escape To target. Entries are *core.Func.
	fnStack []*core.Func

	// eqDecls/eqOrder/eqSeq mint and collect the generated
	// structural comparators `x == y` on composite types needs —
	// deduplicated by operand type, emitted in first-use order
	// (equal.go). eqMark is the file-unique tag baked into the
	// decl names (equal.go's cmpDecl); eqOver reported keeps the
	// eqDeclLimit overflow to a single diagnostic.
	eqDecls map[string]*core.EqDecl
	eqOrder []*core.EqDecl
	eqSeq   int
	eqMark  string
	eqOver  bool

	// showDecls/showOrder/showSeq mint and collect the generated
	// display functions `assert_eq` on composite operand types
	// needs — deduplicated by operand type, emitted in first-use
	// order into the _test.go half (show.go). The names share
	// eqMark's file-unique tag so the two decl families cannot
	// collide.
	showDecls map[string]*core.ShowDecl
	showOrder []*core.ShowDecl
	showSeq   int

	// inTest marks lowering inside a `test` declaration's body —
	// where the generated function binds the `t` identifier
	// assert/assert_eq emit calls against.
	inTest bool

	// subst is a stack of symbol-substitution maps. Match-arm leaves
	// push the map renaming the arm's pattern variables to the fresh
	// temporaries the earned binds were lowered to, so a duplicated
	// arm body (or-patterns, wildcard expansion) stays well-scoped.
	subst []map[*resolve.Symbol]*resolve.Symbol

	diags []diag.Diagnostic
}

func (l *lowerer) tmp() *resolve.Symbol {
	l.tmpSeq++
	return &resolve.Symbol{Name: fmt.Sprintf("tmp%d", l.tmpSeq), Kind: resolve.KindVar}
}

// pkgTmp makes a temporary symbol bound at package scope — a
// VarDecl's hidden scrutinee/tuple var. Its name carries the file's
// eqMark tag (like gomEq*/gomShow*) because sibling members of one
// package share the emitted Go package's namespace: two files each
// minting `var tmp1` collide. References resolve by symbol pointer,
// so only the declared name needs the disambiguation.
func (l *lowerer) pkgTmp() *resolve.Symbol {
	l.tmpSeq++
	return &resolve.Symbol{Name: fmt.Sprintf("tmp%d_%s", l.tmpSeq, l.eqMark), Kind: resolve.KindVar}
}

// tmpBind makes a fresh temporary binder of the given type.
func (l *lowerer) tmpBind(sp diag.Span, typ types.Type) *core.Bind {
	return &core.Bind{Sp: sp, Sym: l.tmp(), Typ: typ}
}

func (l *lowerer) discardBind(sp diag.Span, typ types.Type) *core.Bind {
	return &core.Bind{Sp: sp, Typ: typ, Discard: true}
}

// namedBind binds a checker-named variable. Under an active
// substitution — inside a match arm, whose body may be lowered at
// several leaves (or-pattern alternatives, wildcard-expanded
// variants, guard continuations) — the checked symbol can appear as
// a binder only once file-wide: the second and later occurrences get
// a fresh symbol and the leaf's substitution routes references to it.
// Outside substitution a duplicate is a contract gap left for the
// validator to report.
func (l *lowerer) namedBind(sp diag.Span, sym *resolve.Symbol, typ types.Type) *core.Bind {
	if len(l.subst) > 0 && sym != nil && (l.boundSyms[sym] || l.substSym(sym) != sym) {
		fresh := l.tmp()
		l.subst[len(l.subst)-1][sym] = fresh
		return &core.Bind{Sp: sp, Sym: fresh, Typ: typ}
	}
	l.boundSyms[sym] = true
	return &core.Bind{Sp: sp, Sym: sym, Typ: typ}
}

// varOf makes a reference to a binder's symbol.
func varOf(sp diag.Span, b *core.Bind) *core.Var {
	return &core.Var{Sp: sp, Typ: b.Typ, Sym: b.Sym}
}

// curFn is the innermost enclosing function boundary — the target of
// escape nodes; nil in top-level let initializers.
func (l *lowerer) curFn() *core.Func {
	if len(l.fnStack) == 0 {
		return nil
	}
	return l.fnStack[len(l.fnStack)-1]
}

func (l *lowerer) pushSubst(m map[*resolve.Symbol]*resolve.Symbol) {
	l.subst = append(l.subst, m)
}

func (l *lowerer) popSubst() {
	l.subst = l.subst[:len(l.subst)-1]
}

// substSym resolves a check-side variable symbol to the symbol its
// binder was actually lowered to — the identity outside match arms.
func (l *lowerer) substSym(sym *resolve.Symbol) *resolve.Symbol {
	for _, v := range slices.Backward(l.subst) {
		if ns, ok := v[sym]; ok {
			return ns
		}
	}
	return sym
}

func (l *lowerer) err(sp diag.Span, msg string) {
	l.diags = append(l.diags,
		diag.Error(codeLowering, msg).At(sp))
}

// exported reports whether sym lands on the package's public
// surface — a name the .gomi declares (Env.Exported; spec section
// 5). Nil-sym and missing oracle both answer unexported, which is
// also the package-main behavior.
func (l *lowerer) exported(sym *resolve.Symbol) bool {
	return sym != nil && l.env.Exported != nil && l.env.Exported(sym)
}

// typeAbstract reports whether the interface hides sym's type
// representation. Nil-sym and missing oracle both answer transparent.
func (l *lowerer) typeAbstract(sym *resolve.Symbol) bool {
	return sym != nil && l.env.TypeAbstract != nil && l.env.TypeAbstract(sym)
}

// funcArity is the declared arity of a Gom function symbol — its
// parameter-list length — falling back through the same-file table,
// the Env hook, and finally the flat arity of the reference type.
func (l *lowerer) funcArity(sym *resolve.Symbol, refTyp types.Type) int {
	if a, ok := l.arity[sym]; ok {
		return a
	}
	if l.env.FuncArity != nil {
		if a := l.env.FuncArity(sym); a >= 0 {
			return a
		}
	}
	return flatArity(refTyp)
}

// goSig returns the Go signature facts for a Go function or method —
// from Env, or derived from the Gom view of the reference type.
func (l *lowerer) goSig(sym *resolve.Symbol, refTyp types.Type) GoSig {
	if l.env.GoSig != nil {
		if s, ok := l.env.GoSig(sym); ok {
			return s
		}
	}
	return GoSig{Arity: flatArity(refTyp), Results: l.goResultsOf(refTyp)}
}

// declParamTypes reports a declared callee's *uninstantiated*
// parameter types for the flat-slot convention (flat.go): flat
// arity is positional on the declared arrow chain — instantiation
// may substitute a function type under a type variable, which must
// not widen a slot's arity (`map`'s `f: A -> B` stays arity 1 even
// when B solves to `Int -> Int`). Symbols outside KindFunc — ctor
// applications and value calls — answer nil: ctor fields and
// canonical function *values* keep the canonical repr, so their
// argument slots take no adaptation.
func (l *lowerer) declParamTypes(sym *resolve.Symbol, refTyp types.Type) []types.Type {
	if sym == nil || sym.Kind != resolve.KindFunc {
		return nil
	}
	if sym.IsGo {
		// The raw GoSig keeps the callee's own type parameters
		// rigid — Params is the Go-side view of them.
		if ps := l.goSig(sym, refTyp).Params; ps != nil {
			return ps
		}
		return funcParamTypes(flatSig(refTyp))
	}
	if sig := l.declTypes[sym]; sig != nil {
		return funcParamTypes(flatSig(sig))
	}
	if l.env.FuncType != nil {
		if t, ok := l.env.FuncType(sym); ok {
			return funcParamTypes(flatSig(t))
		}
	}
	return funcParamTypes(flatSig(refTyp))
}

// instantiateGoSig substitutes a generic Go callee's solved type
// arguments — the CallInfo.TypeArgs the checker ordered by the
// signature's declared TypeParams — into the raw parameter and
// result views, so conversion selection sees the instantiated
// shapes the generated `pkg.F[T1, T2]` call will bind at. Unsolved
// arguments (unbound metas — E0407 already stands) leave their
// variable in place.
func instantiateGoSig(sig GoSig, targs []types.Type) GoSig {
	if len(sig.TypeParams) == 0 {
		return sig
	}
	sub := types.Subst{}
	for i, v := range sig.TypeParams {
		if i >= len(targs) {
			break
		}
		sub[v.ID] = types.Chase(targs[i])
	}
	out := sig
	out.Params = substTypes(sig.Params, sub)
	out.ResTypes = substTypes(sig.ResTypes, sub)
	return out
}

// substTypes applies a substitution to a slice of types.
func substTypes(ts []types.Type, sub types.Subst) []types.Type {
	if len(ts) == 0 {
		return ts
	}
	out := make([]types.Type, len(ts))
	for i, t := range ts {
		out[i] = sub.Apply(t)
	}
	return out
}

// flatArity is the *immediate* parameter count of a function type;
// 0 for non-function types. The type is chased first — a let-bound
// function value's type can still be a bound `?n`. A nested Ret is
// not unfolded: `Int -> (Int -> Int)` reports 1, matching the
// declared arity of `fn mk (a) -> (Int -> Int)` and the Go arity of
// `func(a) func(b)` — both are what the count is for. flatSig
// counts the whole chain.
func flatArity(t types.Type) int {
	if fn := sigOf(t); fn != nil {
		return len(fn.Params)
	}
	return 0
}

// goResultsOf derives a Go call's result shape from the Gom view of
// its result type — the contract gaps the Env.GoSig hook overrides:
// Result Unit GoError is read as GoResultsErrOnly, Option as a
// comma-ok (T, bool), a 2-tuple as a two-result call, a 3+-tuple as
// an N-ary call, `Result (Tuple ...) e` as the N-ary trailing-error
// fold, everything else
// as a single result, except builtin Unit which denotes zero results.
// Only the *builtin* Result/Option read this way —
// a file-local `type Result` is one result like any other value.
func (l *lowerer) goResultsOf(t types.Type) core.GoResults {
	if c, ok := types.Chase(t).(*types.Func); ok {
		t = c.Ret
	}
	if l.isUnitCon(t) {
		return core.GoResultsNone
	}
	c, ok := types.Chase(t).(*types.Con)
	if !ok {
		if tup, ok := types.Chase(t).(*types.Tuple); ok {
			if len(tup.Elems) >= 3 {
				return core.GoResultsNary
			}
			return core.GoResultsPair
		}
		return core.GoResultsOne
	}
	switch {
	case l.isResultCon(c) && len(c.Args) == 2:
		if types.Equal(c.Args[0], types.Unit) {
			return core.GoResultsErrOnly
		}
		if tup, ok := types.Chase(c.Args[0]).(*types.Tuple); ok && len(tup.Elems) >= 2 {
			// `Result (A, B, ...) e` — the payload tuple can only
			// come from an N-ary result's trailing-error fold;
			// Go never returns a tuple type.
			return core.GoResultsTupErr
		}
		return core.GoResultsErr
	case l.isOptionCon(c) && len(c.Args) == 1:
		// `Option (Ptr T)` or `Option GoError` spells a
		// nil-able-resulting Go function a binding declared;
		// other Option payloads mean comma-ok.
		// The declared type alone is ambiguous: `Option (Ptr T)`
		// may also stand for a comma-ok `(*T, bool)` result an
		// extern overrode — the registered GoSig answers that
		// correctly as GoResultsOK; this heuristic only serves
		// sources without one (test stubs, unknown symbols) and
		// guesses Nil.
		if p, ok := isCon(c.Args[0], "", "Ptr"); ok && len(p.Args) == 1 {
			return core.GoResultsNil
		}
		if l.isGoError(c.Args[0]) {
			return core.GoResultsNil
		}
		return core.GoResultsOK
	case l.isGoError(t):
		// A bare `GoError` result — only a declared never-nil
		// binding produces it (the type-derived default is
		// `Result Unit GoError`, not this shape).
		return core.GoResultsErrValue
	}
	if tup, ok := types.Chase(t).(*types.Tuple); ok {
		switch len(tup.Elems) {
		case 2:
			return core.GoResultsPair
		case 3, 4, 5, 6, 7, 8:
			return core.GoResultsNary
		}
	}
	return core.GoResultsOne
}

// codeLowering is the diagnostic code lowering uses for contract
// gaps the checker cannot express — an input the typed AST claims is
// valid but that cannot be represented in Core IR. Registered in the
// diag code table (E0901 "lowering invariant violated"); the
// problem record is docs/problems/2026-11-02-lower-input-contract-gaps.md.
const codeLowering diag.Code = "E0901"

// codeEqBudget is the registered user-facing code for the generated-
// comparator minting budget (`==` on an expanding self-applied type
// needs an unbounded set — equal.go's eqDeclLimit).
const codeEqBudget diag.Code = "E0906"

// coreViolation renders a validator violation as a diagnostic —
// compiler-bug evidence surfaced instead of a malformed file.
func coreViolation(v core.Violation) diag.Diagnostic {
	d := diag.Error(codeLowering, fmt.Sprintf("core invariant violation: %s", v.Msg)).
		Set("node", v.Node)
	if v.Span.Valid() {
		d = d.At(v.Span)
	}
	return d
}

// typeKey is the lookup key for a TypeDecl — the qualified type name
// (Qual is "" for the package being compiled).
func typeKey(sym *resolve.Symbol) string {
	return sym.Package + "/" + sym.Name
}

func conKey(c *types.Con) string {
	return c.Qual + "/" + c.Name
}

// isCon reports whether t is a *types.Con with the given
// qualification and name, chasing bound metas first — expression
// types the checker leaves behind are not always fully zonked.
func isCon(t types.Type, qual, name string) (*types.Con, bool) {
	c, ok := types.Chase(t).(*types.Con)
	if !ok || c.Qual != qual || c.Name != name {
		return nil, false
	}
	return c, true
}

// declaredT reports whether c names a type the package declares —
// the index covers sibling files too, so under any member's
// `type Result`/`Option`/`List`/... an unqualified Con *is* the
// local declaration, and every builtin-shape test must consult the
// declaration index before the name.
func (l *lowerer) declaredT(c *types.Con) bool {
	_, ok := l.typeD[conKey(c)]
	return ok
}

// builtinName reports whether c denotes the builtin named type — an
// unqualified name the package does not shadow with its own `type`.
func (l *lowerer) builtinName(c *types.Con, name string) bool {
	return c != nil && c.Qual == "" && c.Name == name && !l.declaredT(c)
}

func (l *lowerer) isResultCon(c *types.Con) bool { return l.builtinName(c, "Result") }
func (l *lowerer) isOptionCon(c *types.Con) bool { return l.builtinName(c, "Option") }

// resultArgs unpacks the *builtin* `Result a e`; ok is false for
// other shapes — including a file-local `type Result`'s Con.
func (l *lowerer) resultArgs(t types.Type) (a, e types.Type, ok bool) {
	c, is := isCon(t, "", "Result")
	if !is || len(c.Args) != 2 || !l.isResultCon(c) {
		return nil, nil, false
	}
	return c.Args[0], c.Args[1], true
}

// typeName renders a type for a panic message — the qualified type
// name for nominal types, the surface form otherwise.
func typeName(t types.Type) string {
	t = types.Chase(t)
	if t == nil {
		return "<unknown>"
	}
	if c, ok := t.(*types.Con); ok {
		if c.Qual == "" {
			return c.Name
		}
		return c.Qual + "." + c.Name
	}
	return t.String()
}

// symKey keys the builtin-interning table — kind and name, so a
// synthesized constructor and a synthesized builtin call can never
// collide on a shared name.
type symKey struct {
	kind resolve.Kind
	name string
}

func (l *lowerer) builtin(key symKey) *resolve.Symbol {
	if l.builtins == nil {
		l.builtins = map[symKey]*resolve.Symbol{}
	}
	s, ok := l.builtins[key]
	if !ok {
		s = &resolve.Symbol{Name: key.name, Kind: key.kind}
		l.builtins[key] = s
	}
	return s
}

// ctorSym returns a shared symbol for a builtin constructor name —
// used when lowering synthesises a reference to `Ok`/`Some` that no
// pattern carried into this file.
func (l *lowerer) ctorSym(name string) *resolve.Symbol {
	return l.builtin(symKey{kind: resolve.KindCtor, name: name})
}

// builtinSym returns a shared symbol for a builtin call — the small
// runtime hooks lowering synthesises (string display/concat).
func (l *lowerer) builtinSym(name string) *resolve.Symbol {
	return l.builtin(symKey{kind: resolve.KindBuiltin, name: name})
}

// variantsOf returns the constructor set of a nominal type — the
// file's own TypeDecls first (a local `type Result` shadows the
// builtin shape), then the builtin shapes, then the Env oracle.
// A nil or foreign Con yields nil — the caller reports the gap.
func (l *lowerer) variantsOf(c *types.Con) []Variant {
	if c == nil {
		return nil
	}
	if d, ok := l.typeD[conKey(c)]; ok {
		if s, ok := d.Body.(*check.SumType); ok {
			sub := types.Subst{}
			for i, tp := range d.TypeParams {
				if i < len(c.Args) && tp != nil {
					sub[tp.ID] = c.Args[i]
				}
			}
			out := make([]Variant, len(s.Variants))
			for i, v := range s.Variants {
				fields := make([]check.TField, len(v.Fields))
				for j, f := range v.Fields {
					fields[j] = f
					if len(sub) > 0 {
						fields[j].Type = sub.Apply(f.Type)
					}
				}
				out[i] = Variant{Sym: v.Sym, Fields: fields}
			}
			return out
		}
	}
	// The builtin shapes come after the declaration index: a
	// file-local `type Result`/`type Option` — sum, record, or
	// alias — shadows the name, and isResultCon/isOptionCon refuse
	// the reading. This only matters for hand-built inputs; check
	// never produces these variants for a declared name.
	if l.isResultCon(c) && len(c.Args) == 2 {
		return []Variant{
			{Sym: l.ctorSym("Ok"), Fields: []check.TField{{Index: 0, Type: c.Args[0]}}},
			{Sym: l.ctorSym("Err"), Fields: []check.TField{{Index: 0, Type: c.Args[1]}}},
		}
	}
	if l.isOptionCon(c) && len(c.Args) == 1 {
		return []Variant{
			{Sym: l.ctorSym("Some"), Fields: []check.TField{{Index: 0, Type: c.Args[0]}}},
			{Sym: l.ctorSym("None")},
		}
	}
	if l.env.Types != nil {
		return l.env.Types.Variants(c)
	}
	return nil
}

// ctorFields returns the declared payload slots of the variant sym
// constructs, for the CtorApp/CtorRef node to carry — the unit's own
// declaration tables and the Env oracle, so a sibling-file or
// imported ADT's named payload reaches the emitted literal. Nil
// means the constructor's slots are positional (V0, V1, ...).
func (l *lowerer) ctorFields(sym *resolve.Symbol, ret types.Type) []core.TField {
	c, ok := types.Chase(ret).(*types.Con)
	if !ok {
		return nil
	}
	for _, v := range l.variantsOf(c) {
		if v.Sym == sym {
			return l.tfields(v.Fields)
		}
	}
	return nil
}

// recordFields lists a record type's declared fields — from the
// file's own record TypeDecl or the Env oracle. nil for non-records.
func (l *lowerer) recordFields(recTyp types.Type) []check.TField {
	c, ok := types.Chase(recTyp).(*types.Con)
	if !ok {
		return nil
	}
	if d, ok := l.typeD[conKey(c)]; ok {
		if r, ok := d.Body.(*check.RecordType); ok {
			return r.Fields
		}
	}
	if l.env.Types != nil {
		return l.env.Types.Fields(c)
	}
	return nil
}

// singleField reports whether recTyp is a one-field record emitted
// as the Go defined type `type X F` — field access unwraps, literals
// convert, `with` rebuilds. A record whose sole field is a bare type
// parameter stays a struct: Go forbids `type X[A any] A`.
func (l *lowerer) singleField(recTyp types.Type) (check.TField, bool) {
	c, ok := types.Chase(recTyp).(*types.Con)
	if !ok {
		return check.TField{}, false
	}
	if d, ok := l.typeD[conKey(c)]; ok {
		return check.DefinedField(d)
	}
	if l.env.Types != nil {
		return l.env.Types.DefinedField(c)
	}
	return check.TField{}, false
}

// fieldFloat reports whether a defined-type field's emitted Go type
// is floating-point — `Float`/`Float64`. The field itself may be a
// defined type (`{z: Score}` where Score wraps `Float`):
// definedUnderlying peels the chain to the emitted shape. A
// `*types.Go` field's underlying is not knowable here; such fields
// are rare and take the conservative path (no literal-sign
// folding).
func (l *lowerer) fieldFloat(local bool, f check.TField) bool {
	seen := map[string]bool{}
	t := f.Type
	for {
		c, ok := types.Chase(t).(*types.Con)
		if !ok {
			return false
		}
		if c.Qual == "" {
			// An unqualified constructor means the builtin only
			// when the record owning the field is file-local AND
			// the file does not shadow the name (`builtinName`);
			// in an imported record an unqualified `Float` was
			// spelled in ITS package — the caller's own
			// `type Float` must not capture it.
			if local {
				if l.builtinName(c, "Float") || l.builtinName(c, "Float32") || l.builtinName(c, "Float64") {
					return true
				}
			} else if c.Name == "Float" || c.Name == "Float32" || c.Name == "Float64" {
				return true
			}
		}
		key := conKey(c)
		if seen[key] {
			return false
		}
		seen[key] = true
		sf, single := l.singleField(t)
		if !single {
			return false
		}
		t = sf.Type
		// The next peel step's field is owned by this record —
		// locality follows the record being unwrapped.
		local = c.Qual == ""
	}
}

// recLocal reports whether a declared record type belongs to the
// package being compiled — the locality that scopes unqualified
// field names in fieldFloat.
func recLocal(t types.Type) bool {
	c, ok := types.Chase(t).(*types.Con)
	return !ok || c.Qual == ""
}

// fieldIndex resolves a record field's declaration index — from the
// file's own record TypeDecl or the Env oracle. -1 when unknown.
func (l *lowerer) fieldIndex(recTyp types.Type, sym *resolve.Symbol) int {
	if sym == nil {
		return -1
	}
	for i, f := range l.recordFields(recTyp) {
		if f.Sym == sym {
			return i
		}
	}
	return -1
}

// --- declarations ---

func (l *lowerer) decl(d check.Decl, out *core.File) {
	switch d := d.(type) {
	case *check.FnDecl:
		if !l.env.Tests && d.Sym != nil && d.Sym.TestOnly {
			// A `@test fn` is test-only code: checked but not
			// lowered under gom build (spec 11.6).
			return
		}
		if d.Sym != nil && d.Sym.TestOnly {
			// Display helpers the body mints belong to the test
			// half, like a `test` block's.
			l.inTest = true
			defer func() { l.inTest = false }()
		}
		if d.Body == nil {
			// An `@extern fn` signature declares a function whose
			// body is hand-written Go in the same generated
			// package. No Core body exists to lower, but the node
			// keeps the canonical signature and declared arity so
			// codegen can emit the backing type witness. The
			// declaration also claims the package-scope name under
			// the exported spelling — sibling references must emit
			// the same identifier the hand-written implementation
			// defines.
			sig := flatSig(d.Sig)
			fn := &core.Func{Sp: d.Sp, Sig: sig}
			fn.Params = l.paramBinds(d.Params, fn)
			out.Decls = append(out.Decls, &core.FuncDecl{
				Sp: d.Sp, Sym: d.Sym,
				TypeParams: d.TypeParams,
				Exported:   l.exported(d.Sym),
				Extern:     true,
				Fn:         fn,
			})
			return
		}
		sig := flatSig(d.Sig)
		if sig == nil {
			var ps []types.FuncParam
			for _, p := range d.Params {
				ps = append(ps, types.FuncParam{Type: p.Pat.Type()})
			}
			sig = flatSig(types.Fn(d.Body.Type(), ps...))
		}
		fn := &core.Func{Sp: d.Sp, Sig: sig}
		fn.Params = l.paramBinds(d.Params, fn)
		// Parameters of ≥2-arrow function type carry the flat repr
		// for this body (docs/decisions/2026-11-18-flat-fn-params.md).
		savedFlat, savedFlatSrc := l.flat, l.flatSrc
		l.flat, l.flatSrc = map[*resolve.Symbol]int{}, map[*resolve.Symbol]core.Expr{}
		for _, b := range fn.Params {
			if b == nil || b.Sym == nil {
				continue
			}
			if k := flatParamArity(b.Typ); k >= 2 {
				l.flat[b.Sym] = k
			}
		}
		l.fnStack = append(l.fnStack, fn)
		s := &seq{}
		l.paramPrelude(d.Params, fn.Params, s)
		// Lower the tail before reading s.lets — composite literal
		// field order is too subtle to rely on here.
		tail := l.expr(s, d.Body)
		fn.Body = &core.Body{Lets: s.lets, Tail: tail}
		l.fnStack = l.fnStack[:len(l.fnStack)-1]
		l.flat, l.flatSrc = savedFlat, savedFlatSrc
		l.markTailCalls(fn, d.Sym, d.TypeParams)
		l.markConsCalls(fn, d.Sym, d.TypeParams)
		if fn.TailLoop {
			// The loop rebinds the parameter registers, so anything
			// a capture can reach needs its own per-iteration copy.
			l.snapshotCapturedParams(fn)
		}
		out.Decls = append(out.Decls, &core.FuncDecl{
			Sp: d.Sp, Sym: d.Sym, Fn: fn,
			TypeParams: d.TypeParams,
			IsEntry:    l.isEntryPoint(out.Package, d.Sym, fn),
			Exported:   l.exported(d.Sym),
			TailRec:    d.TailRec && d.Sym != nil,
			Method:     d.Method,
			MethodName: d.MethodName,
		})
	case *check.LetDecl:
		if !l.env.Tests && testOnlyPat(d.Pat) {
			// A `@test let` is test-only code (spec 11.6).
			return
		}
		if testOnlyPat(d.Pat) {
			l.inTest = true
			defer func() { l.inTest = false }()
		}
		if d.Extern {
			// `@extern let` — the var is hand-written Go, or
			// generated when //gom:embed patterns ride along.
			v, _ := d.Pat.(*check.VarPat)
			out.Decls = append(out.Decls, &core.VarDecl{
				Sp: d.Sp, Sym: v.Sym,
				Extern:   true,
				Embed:    d.Embed,
				Typ:      d.Pat.Type(),
				Exported: l.exported(v.Sym),
			})
			return
		}
		l.letDecl(d, out)
	case *check.TypeDecl:
		if !l.env.Tests && d.Sym != nil && d.Sym.TestOnly {
			// A type declared in a `_test.gom` file is test-only
			// code: checked but not lowered under gom build.
			return
		}
		body := l.typeBody(d.Body)
		if _, ok := check.DefinedField(d); ok {
			body.(*core.TRecord).Defined = true
		}
		out.Decls = append(out.Decls, &core.TypeDecl{
			Sp: d.Sp, Sym: d.Sym, TypeParams: d.TypeParams,
			Exported: l.exported(d.Sym), Abstract: l.typeAbstract(d.Sym),
			Body: body,
		})
	case *check.TestDecl:
		if !l.env.Tests {
			// spec 11.6: gom build checks tests but emits no test
			// code — that is gom test's output.
			return
		}
		fn := &core.Func{
			Sp:  d.Sp,
			Sig: types.Fn(d.Body.Type()),
		}
		l.fnStack = append(l.fnStack, fn)
		l.inTest = true
		s := &seq{}
		tail := l.expr(s, d.Body)
		fn.Body = &core.Body{Lets: s.lets, Tail: tail}
		l.inTest = false
		l.fnStack = l.fnStack[:len(l.fnStack)-1]
		out.Decls = append(out.Decls, &core.TestDecl{
			Sp: d.Sp, Name: d.Name, NameSp: d.NameSp, Fn: fn,
		})
	default:
		panic("unreachable")
	}
}

// testOnlyPat reports whether a top-level let pattern binds a
// test-only symbol — a `@test let` definition.
func testOnlyPat(p check.Pat) bool {
	for _, v := range boundVars(p) {
		if v.sym != nil && v.sym.TestOnly {
			return true
		}
	}
	return false
}

func (l *lowerer) typeBody(b check.TypeBody) core.TypeBody {
	switch b := b.(type) {
	case *check.SumType:
		out := &core.TSum{Sp: b.Sp}
		for _, v := range b.Variants {
			out.Variants = append(out.Variants, core.TVariant{
				Sp: v.Sp, Sym: v.Sym, Fields: l.tfields(v.Fields),
			})
		}
		return out
	case *check.RecordType:
		return &core.TRecord{Sp: b.Sp, Fields: l.tfields(b.Fields)}
	case *check.AliasType:
		return &core.TAlias{Sp: b.Sp, Type: b.Type}
	case *check.AbstractType:
		return &core.TAbstract{Sp: b.Sp}
	default:
		panic("unreachable")
	}
}

func (l *lowerer) tfields(fs []check.TField) []core.TField {
	out := make([]core.TField, len(fs))
	for i, f := range fs {
		out[i] = core.TField{
			Sp: f.Sp, Name: f.Name, Label: f.Label, Index: f.Index,
			Sym: f.Sym, Type: f.Type, Tag: f.Tag,
		}
	}
	return out
}

// letDecl lowers a top-level `let pat = e`.
//
//   - `let x = e` becomes one VarDecl, except a static function alias
//     becomes a canonical named FuncDecl wrapper (ValueAlias).
//   - a deep-irrefutable pattern (tuple/record/as/`[..rest]`
//     compositions, wildcard) binds a shared hidden temporary VarDecl
//     and one VarDecl per bound variable initialised by pure
//     projection — again except a static-alias binding, whose
//     function value would otherwise route a package-initialization
//     cycle through the hidden aggregate (`let (again, _) =
//     (count, 0)`; docs/decisions/2026-11-05-aggregate-function-bindings.md).
//   - a tested pattern — a single-variant constructor pattern is the
//     only one the pattern checker should admit, but refutable
//     patterns are still meaningful — compiles to a match on the
//     shared temporary whose leaf yields the bound variables as a
//     tuple (or the single variable, or Unit when nothing binds).
//     One VarDecl per bound variable then projects the tuple. The
//     match is emitted even when every binding became a wrapper:
//     the initializer still runs — and can still panic — eagerly.
//
// This replaces the earlier scheme that projected every pattern with
// fabricated FieldGet nodes; patterns that need a test can only be
// lowered through the decision tree.
func (l *lowerer) letDecl(d *check.LetDecl, out *core.File) {
	if v, ok := d.Pat.(*check.VarPat); ok {
		if l.staticAliases[v.Sym] {
			// A block initializer still carries effects — the trace
			// peeled it to reach the element, so the wrapper cannot
			// stand in for it. Keep `d.Value` eager under a hidden
			// variable, the same role a destructure's shared
			// temporary plays.
			if l.aliasInit[v.Sym] {
				tmpSym := l.pkgTmp()
				tmpSym.TestOnly = testOnlyPat(d.Pat)
				out.Decls = append(out.Decls, &core.VarDecl{
					Sp: d.Sp, Sym: tmpSym, Body: l.exprBody(d.Value),
					DiagName: "let " + patText(d.Pat),
				})
			}
			out.Decls = append(out.Decls, l.aliasWrapper(v.Span(), v.Sym))
			return
		}
		out.Decls = append(out.Decls, &core.VarDecl{
			Sp: d.Sp, Sym: v.Sym, Body: l.exprBody(d.Value),
			Exported: l.exported(v.Sym),
		})
		return
	}
	// Every other pattern shares a hidden package-level temporary.
	// A `@test let`'s temporaries inherit the marker so codegen keeps
	// them out of production output along with the bound variables.
	// pkgTmp file-tags the name — the var is package scope, so
	// sibling files minting the same tmpN would collide.
	testOnly := testOnlyPat(d.Pat)
	tmpSym := l.pkgTmp()
	tmpSym.TestOnly = testOnly
	out.Decls = append(out.Decls, &core.VarDecl{
		Sp: d.Sp, Sym: tmpSym, Body: l.exprBody(d.Value),
		DiagName: "let " + patText(d.Pat),
	})
	tmpVar := func() core.Atom {
		return &core.Var{Sp: d.Sp, Typ: d.Value.Type(), Sym: tmpSym}
	}
	if _, ok := d.Pat.(*check.WildPat); ok {
		return
	}
	if deepPure(d.Pat) {
		for _, b := range l.pureBinds(d.Pat, tmpVar()) {
			if l.staticAliases[b.sym] {
				out.Decls = append(out.Decls, l.aliasWrapper(b.sp, b.sym))
				continue
			}
			out.Decls = append(out.Decls, &core.VarDecl{
				Sp:       b.sp,
				Sym:      b.sym,
				Body:     &core.Body{Tail: b.atom},
				Exported: l.exported(b.sym),
			})
		}
		return
	}
	// Tested pattern: a match yielding the bound variables.
	vars := boundVars(d.Pat)
	resT := boundVarsType(vars)
	states := []*armState{{
		sp:   d.Pat.Span(),
		todo: []oblig{{subj: tmpVar(), pat: d.Pat}},
		leaf: boundVarsLeaf(vars),
	}}
	s := &seq{}
	tree := l.compile(states, tmpVar(), s, resT)
	body := &core.Body{Lets: s.lets, Tail: &core.Match{
		Sp: d.Pat.Span(), Typ: resT, Tree: tree,
	}}
	if dl, ok := tree.(*core.DLeaf); ok {
		body.Lets = append(body.Lets, dl.Body.Lets...)
		body.Tail = dl.Body.Tail
	}
	// discardDecl emits the match's value under a hidden name — the
	// pattern test must still run at initialization even when the
	// bindings below it are wrappers or absent.
	discardDecl := func() {
		dsym := l.pkgTmp()
		dsym.TestOnly = testOnly
		out.Decls = append(out.Decls, &core.VarDecl{
			Sp: d.Sp, Sym: dsym, Body: body,
			DiagName: "let " + patText(d.Pat),
		})
	}
	switch len(vars) {
	case 0:
		discardDecl()
	case 1:
		if l.staticAliases[vars[0].sym] {
			discardDecl()
			out.Decls = append(out.Decls, l.aliasWrapper(vars[0].sp, vars[0].sym))
			break
		}
		out.Decls = append(out.Decls, &core.VarDecl{
			Sp: d.Sp, Sym: vars[0].sym, Body: body,
			Exported: l.exported(vars[0].sym),
		})
	default:
		tupSym := l.pkgTmp()
		tupSym.TestOnly = testOnly
		out.Decls = append(out.Decls, &core.VarDecl{
			Sp: d.Sp, Sym: tupSym, Body: body,
			DiagName: "let " + patText(d.Pat),
		})
		for i, v := range vars {
			if l.staticAliases[v.sym] {
				out.Decls = append(out.Decls, l.aliasWrapper(v.sp, v.sym))
				continue
			}
			out.Decls = append(out.Decls, &core.VarDecl{
				Sp:  d.Sp,
				Sym: v.sym,
				Body: &core.Body{Tail: &core.FieldGet{
					Sp: d.Sp, Typ: v.typ,
					Recv:  &core.Var{Sp: d.Sp, Typ: resT, Sym: tupSym},
					Index: i,
				}},
				Exported: l.exported(v.sym),
			})
		}
	}
}

// aliasWrapper emits a static-alias binding's canonical named
// wrapper — the ValueAlias FuncDecl that applies the binding's
// element expression directly. Callers guarantee staticAliases[sym],
// which means a function-typed element rooted in a local function
// (staticalias.Classify), so the flat signature exists and the call
// convention is the same arity-one shape P2-2b established for
// `let g = f`.
func (l *lowerer) aliasWrapper(sp diag.Span, sym *resolve.Symbol) *core.FuncDecl {
	elem := l.aliasElems[sym]
	sig := flatSig(elem.Type())
	if sig == nil {
		panic("unreachable") // staticAliases implies a function-typed element
	}
	wrapper := l.closureOf(sp, sig, sig.Params[:1], func(s *seq, params []core.Atom) core.Expr {
		fn := l.atom(s, elem)
		return l.applyAtom(s, sp, retAfter(sig, 1), fn, params)
	})
	return &core.FuncDecl{
		Sp: sp, Sym: sym, ValueAlias: true, Fn: wrapper.Fn,
		Exported: l.exported(sym),
	}
}

// paramBinds lowers a parameter list to Core binders. Destructuring
// parameters bind a fresh temporary; the destructure is folded into
// the function body's head by paramPrelude.
func (l *lowerer) paramBinds(params []check.Param, fn *core.Func) []*core.Bind {
	out := make([]*core.Bind, len(params))
	for i, p := range params {
		pt := paramType(fn.Sig, i, p.Pat.Type())
		switch pat := p.Pat.(type) {
		case *check.VarPat:
			out[i] = l.namedBind(pat.Sp, pat.Sym, pt)
		case *check.WildPat:
			out[i] = l.discardBind(pat.Sp, pt)
		case *check.LitPat:
			// `()`-style literal parameter — discards its Unit value.
			out[i] = l.discardBind(pat.Sp, pt)
		case *check.AsPat, *check.CtorPat, *check.ListPat, *check.OrPat, *check.RecordPat, *check.TuplePat:
			out[i] = l.tmpBind(pat.Span(), pt)
		case *check.TypePat:
			panic("unreachable")
		default:
			panic("unreachable")
		}
	}
	return out
}

// paramPrelude emits the destructuring work for non-trivial parameter
// patterns into the head of the function body's sequence.
func (l *lowerer) paramPrelude(params []check.Param, binds []*core.Bind, s *seq) {
	for i, p := range params {
		switch p.Pat.(type) {
		case *check.VarPat, *check.WildPat, *check.LitPat:
		case *check.AsPat, *check.CtorPat, *check.ListPat, *check.OrPat, *check.RecordPat, *check.TuplePat:
			l.destructure(s, p.Pat, varOf(p.Pat.Span(), binds[i]))
		case *check.TypePat:
			panic("unreachable")
		default:
			panic("unreachable")
		}
	}
}

func paramType(sig *types.Func, i int, fallback types.Type) types.Type {
	if sig != nil && i < len(sig.Params) {
		return sig.Params[i].Type
	}
	return fallback
}

package check

import (
	gotypes "go/types"

	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/types"
)

// Signature is the Gom-level view of a symbol the checker did not
// declare itself — an imported function, a Go function or method, a
// builtin name, or an imported type. Type may contain *types.Var for
// the symbol's own type parameters; each use site instantiates them
// with fresh metas.
type Signature struct {
	Type types.Type
	// Variadic marks a Go callee whose final parameter is variadic:
	// the number of applied arguments may then exceed Arity-1 and a
	// `..spread` is allowed as the last argument.
	Variadic bool
	// DeclArity is the callee's own declared parameter count — what
	// CallInfo.Arity records (docs/design.md section 2.1). It differs
	// from the flattened parameter count of Type exactly when the
	// callee returns a function: `fn mk () -> (Int -> Int)` flattens
	// to two parameters but declares one. A value <= 0 means "derive
	// it": the outer parameter count of Type — which is the declared
	// count whenever Type keeps the unflattened declared shape —
	// or the flattened count when Type is not a function. (Every Gom
	// callee has at least one parameter, even if only `()`, so 0 is
	// never a real declared arity.)
	DeclArity int
	// TypeParams is the callee's own rigid type variables in declared
	// order. A generic Go function keeps sig.TypeParams()'s order
	// here — which may differ from the first-occurrence order
	// instantiate would derive — so CallInfo.TypeArgs lines up with
	// the emitted `pkg.F[T1, T2]`. Nil for monomorphic signatures and
	// for Gom-declared callees (whose declared order is the
	// first-occurrence order instantiate already derives).
	TypeParams []*types.Var
	// GoConstraints runs parallel to TypeParams for a generic Go
	// callee: the constraint each type argument must satisfy at the
	// boundary (spec section 8.5). The checker validates the solved
	// type arguments against it once inference finishes (E0508).
	GoConstraints []GoConstraint
	// PointerReceiver marks a Go method whose declared receiver is
	// `*T`. Method selection signatures are receiver-free in Type, so
	// the temporary-receiver lint needs this bit separately.
	PointerReceiver bool
}

// GoConstraintKind is the admitted constraint class of a generic Go
// callee's type parameter (spec section 8.5).
type GoConstraintKind int

const (
	// GoConstraintAny is the `any` constraint — every type argument
	// satisfies it, so nothing is validated.
	GoConstraintAny GoConstraintKind = iota + 1
	// GoConstraintComparable is the `comparable` constraint — the
	// type argument's emitted Go representation must be comparable.
	GoConstraintComparable
	// GoConstraintSlice is the `~[]E` shape: the argument's emitted
	// Go representation must underlie a slice whose element is the
	// representation of the TypeParams entry at Elem.
	GoConstraintSlice
	// GoConstraintMap is the `~map[K]V` shape: the argument's repr
	// must underlie a map whose key and value are the reprs of the
	// TypeParams entries at Key and Val.
	GoConstraintMap
	// GoConstraintUnion is a union of concrete terms — basic types
	// under `~` like cmp.Ordered, exact spellings like
	// `[]byte | string`, or the admitted exact slice/callback/named
	// shapes that mention another type parameter of the same
	// signature (`[]T`, `func() []T`, `*pkg.Signal[[]T]`). The
	// argument's repr must be a member of Terms.
	GoConstraintUnion
)

// GoUnionTerm is one member of a union constraint: Approx is the
// `~` flag — a tilde term admits representations whose underlying
// type is Type, an exact term admits identical representations.
// Type is the go/types identity of the term; the checker treats it
// as opaque and hands membership to the GoConstraintSource oracle.
type GoUnionTerm struct {
	Type   gotypes.Type
	Approx bool
}

// GoConstraint is the admissible constraint of one type parameter.
// Kind selects the judgment; Elem/Key/Val index the same
// signature's TypeParams for the structural shapes (-1 when unset);
// Terms carries a union's members; TypeParamRefs indexes the type
// parameters appearing inside those union terms; Desc spells the
// constraint for diagnostics (its Go-source form, e.g. `cmp.Ordered`
// or `~[]E`).
type GoConstraint struct {
	Kind          GoConstraintKind
	Elem          int
	Key           int
	Val           int
	Terms         []GoUnionTerm
	TypeParamRefs []int
	Desc          string
}

// GoConstraintSource answers membership of the widened spec-8.5
// constraint set — the structural `~[]E`/`~map[K]V` shapes and the
// concrete-term unions — over the emitted Go representation. The
// checker cannot spell representation underliers or term
// identities on its own (they live behind *types.Go handles and
// the go/types oracle), so the source that mapped the signature
// judges. Sources that do not implement it leave every widened
// constraint unsatisfied — an honest rejection, never a silent
// pass.
type GoConstraintSource interface {
	// GoSatisfies reports whether the solved type argument at index
	// i of targs satisfies constraint c; targs is the call's full
	// solved argument list so cross-parameter shapes (`S ~[]E`)
	// read their operands from it. GoVerdictUnproven means the
	// oracle could not map the argument at all — the checker then
	// falls back to comparing the constraint's operand type
	// arguments Gom-side (decision 2026-11-23-goslice-gom-elem).
	GoSatisfies(targs []types.Type, i int, c GoConstraint) GoVerdict
}

// GoConstraintTermSource spells one union-constraint term in the Gom
// type space under the call's current type arguments. It is optional:
// sources that cannot map terms simply do not participate in the narrow
// forward inference of spec section 8.5. typeParam reports whether the
// term itself mentions at least one callee type parameter.
type GoConstraintTermSource interface {
	GoConstraintTermType(targs []types.Type, term GoUnionTerm) (pattern types.Type, typeParam bool, ok bool)
}

// GoVerdict is the oracle's three-way answer for a widened
// constraint: Yes admits, No rejects, Unproven defers to the
// checker's Gom-side structural comparison (an argument the
// boundary cannot map — a Gom-declared element inside
// `Go.Slice`/`Go.Map`/`List` — is not automatically false).
type GoVerdict int

const (
	GoVerdictNo GoVerdict = iota
	GoVerdictYes
	GoVerdictUnproven
)

// SignatureSource supplies the signatures of symbols not declared in
// the file being checked: imported module members, Go functions and
// methods (filled by internal/goimport in later tasks), and names the
// resolver bound in the builtin scope. The checker consults it when a
// referenced symbol has no type in its own declaration environment.
//
// A nil source means "no external signatures"; the checker still knows
// the builtin-scope constructors and functions in builtinSigs.
type SignatureSource interface {
	// SignatureOf returns the signature for sym, or false when the
	// source does not know it.
	SignatureOf(sym *resolve.Symbol) (Signature, bool)
}

// MapSource is a SignatureSource backed by a fixed map — the form
// tests and early drivers use.
type MapSource map[*resolve.Symbol]Signature

// SignatureOf returns the signature stored for sym.
func (m MapSource) SignatureOf(sym *resolve.Symbol) (Signature, bool) {
	sig, ok := m[sym]
	return sig, ok
}

// Chain returns a SignatureSource consulting each source in order.
func Chain(sources ...SignatureSource) SignatureSource {
	return chain(sources)
}

type chain []SignatureSource

func (c chain) SignatureOf(sym *resolve.Symbol) (Signature, bool) {
	for _, s := range c {
		if s == nil {
			continue
		}
		if sig, ok := s.SignatureOf(sym); ok {
			return sig, true
		}
	}
	return Signature{}, false
}

// MethodOf forwards the optional MethodSource protocol through the
// chain — the first source implementing it and knowing the method
// wins.
func (c chain) MethodOf(recv types.Type, name string) (*resolve.Symbol, Signature, bool) {
	for _, s := range c {
		ms, ok := s.(MethodSource)
		if !ok {
			continue
		}
		if sym, sig, ok := ms.MethodOf(recv, name); ok {
			return sym, sig, true
		}
	}
	return nil, Signature{}, false
}

// TypeDecls forwards the optional TypeDeclSource protocol through
// the chain — the concatenation of every implementing source's
// loaded type declarations.
func (c chain) TypeDecls() []*TypeDecl {
	var out []*TypeDecl
	for _, s := range c {
		if src, ok := s.(TypeDeclSource); ok {
			out = append(out, src.TypeDecls()...)
		}
	}
	return out
}

// TypeDeclsFor forwards the ScopedTypeDeclSource protocol through
// the chain — a scoped source answers within the import closure;
// an unscoped one keeps answering its whole table (the caller
// treats it as trusted ambient decls, like the stdlib's).
func (c chain) TypeDeclsFor(roots []string) []*TypeDecl {
	var out []*TypeDecl
	for _, s := range c {
		if sc, ok := s.(ScopedTypeDeclSource); ok {
			out = append(out, sc.TypeDeclsFor(roots)...)
		} else if ts, ok := s.(TypeDeclSource); ok {
			out = append(out, ts.TypeDecls()...)
		}
	}
	return out
}

// builtinTVar hands out the rigid variables used by the builtin
// signatures below. They are created once per checker so two builtin
// signatures never share a variable by accident.
type builtinTVar struct {
	next int
	vars map[string]*types.Var
}

func (b *builtinTVar) named(name string) *types.Var {
	if b.vars == nil {
		b.vars = map[string]*types.Var{}
	}
	if v, ok := b.vars[name]; ok {
		return v
	}
	v := &types.Var{ID: builtinVarBase + b.next, Name: name}
	b.next++
	b.vars[name] = v
	return v
}

// builtinVarBase starts the ID range of the rigid variables appearing
// in builtin signatures, kept clear of the IDs a checker hands out for
// declared type parameters (which count up from 0 per declaration —
// Var identity is its ID, so colliding ranges would equate distinct
// variables when a file declares `a` and a builtin uses `a` too).
const builtinVarBase = 1 << 20

// builtinSigs are the signatures the checker itself knows: the
// constructors of the builtin-scope sum types Option and Result (spec
// section 3.1) and the compiler-provided functions assert, assert_eq
// and todo (spec section 11.4 and the diagnostics' placeholder fixes).
// They are keyed by symbol name and consulted only for symbols the
// declaration environment and the SignatureSource do not cover —
// builtin-scope symbols carry Package == "" (internal/types.Con).
//
// stdlib-level names (List.map, Chan.send, show, ...) are not
// here: they belong to real packages and arrive through a
// SignatureSource once the resolver learns them.
func builtinSigs(v *builtinTVar) map[string]Signature {
	a := v.named("a")
	e := v.named("e")
	return map[string]Signature{
		// Option a = | Some a | None
		"Some": {Type: types.Fn(types.Option(a), types.P(a))},
		"None": {Type: types.Option(a)},
		// Result a e = | Ok a | Err e
		"Ok":  {Type: types.Fn(types.Result(a, e), types.P(a))},
		"Err": {Type: types.Fn(types.Result(a, e), types.P(e))},
		// assert cond : Unit
		"assert": {Type: types.Fn(types.Unit, types.P(types.Bool))},
		// assert_eq actual expected : Unit — the no-function
		// restriction of `==` (spec 11.4) is enforced at the call.
		"assert_eq": {Type: types.Fn(types.Unit, types.P(a), types.P(a))},
		// snapshot value key : Unit — records value's display text
		// under a string key inside a test block.
		"snapshot": {Type: types.Fn(types.Unit, types.P(a), types.P(types.String))},
		// todo () : a — diverges (panics) when reached.
		"todo": {Type: types.Fn(v.named("todo_ret"), types.P(types.Unit))},
		// not x : Bool — the `!` negation builtin (its lowering
		// emits `!x`). A signature is what makes `not` usable as a
		// function value.
		"not": {Type: types.Fn(types.Bool, types.P(types.Bool))},
	}
}

// isConv reports whether sym names the `Go.conv` conversion builtin
// (spec section 8.4): the `conv` member of the compiler-owned Go
// namespace, a KindBuiltin symbol with Package "Go".
func isConv(sym *resolve.Symbol) bool {
	return sym != nil && sym.Kind == resolve.KindBuiltin &&
		sym.Name == "conv" && sym.Package == "Go"
}

// isNil reports whether sym names the `Go.nil` universal nil
// builtin (decision 2026-11-23-nil-spelling): the `nil` member of
// the compiler-owned Go namespace, a KindBuiltin symbol with
// Package "Go".
func isNil(sym *resolve.Symbol) bool {
	return sym != nil && sym.Kind == resolve.KindBuiltin &&
		sym.Name == "nil" && sym.Package == "Go"
}

// isTryAs reports whether sym names the `Go.try_as` extraction
// builtin (decision 2026-11-24-go-any-extraction): the `try_as`
// member of the compiler-owned Go namespace.
func isTryAs(sym *resolve.Symbol) bool {
	return sym != nil && sym.Kind == resolve.KindBuiltin &&
		sym.Name == "try_as" && sym.Package == "Go"
}

// isGoAny reports whether t is the empty-interface type `Go.Any`
// (types.GoAny): a wanted `any` accepts every argument
// (spec 8.1.7).
func isGoAny(t types.Type) bool {
	con, ok := t.(*types.Con)
	return ok && con.Qual == "Go" && con.Name == "Any"
}

// MethodSource is an optional extension a SignatureSource may
// implement to expose methods of Go named types: the checker
// consults it when a select's receiver has a Go type (a types.Go,
// the builtin GoError, or a Ptr to one) and the selector did not
// resolve to an ordinary member symbol. internal/goimport answers
// it with go/types method sets; sources that do not implement it
// leave `x.M` on a Go receiver as an ordinary "no field or method"
// miss.
type MethodSource interface {
	// MethodOf returns the method symbol and signature of name on
	// the Go named type behind recv (a *types.Go or the builtin
	// GoError, possibly under Ptr), or false when the type has no
	// such method.
	MethodOf(recv types.Type, name string) (*resolve.Symbol, Signature, bool)
}

// NilableSource is an optional extension a SignatureSource may
// implement to answer nil-ability questions about Go named types
// — knowledge only the go/types side has, since a *types.Go
// handle carries just its NamedRef. Sources that do not implement
// it leave named Go types judged non-nilable — every type a real
// FuncN con carries comes through the loader, which does.
type NilableSource interface {
	// NilableGoRef reports whether the named Go type behind ref is
	// a method-bearing interface (`net.Error`, `io.Reader`, user
	// interfaces) — the nil-able a derived `(I, error)` view's
	// payload wraps in Option (internal/goimport's mapping.go
	// rule, mirrored for `Go.fnN`'s derived type).
	NilableGoRef(ref types.NamedRef) bool
	// NilableUnderlying reports whether ref's underlying type can
	// hold nil at all — interfaces (method-bearing or empty),
	// slices, maps, channels, funcs and pointers — the question
	// `Option`'s Gom→Go boundary asks (`None` maps to nil).
	NilableUnderlying(ref types.NamedRef) bool
}

// ExternIssue is one problem a source found while binding an `extern`
// entry to its Go member — a missing member, a parameter the Go
// signature cannot support, a result shape the declared type does not
// admit. The checker reports each at the extern declaration (E0509);
// Data carries the structured detail the diagnostic renders (the
// declared view and the raw Go signature, when binding reached it).
type ExternIssue struct {
	Message string
	Data    map[string]any
}

// ExternSource is an optional extension a SignatureSource may
// implement to bind an `extern go "pkg" { fn F ... }` declaration to
// the Go member it overrides. The checker hands the declared
// (Gom-facing) signature down; the source answers the signature the
// member exposes under the override — the declared type plus the
// facts only the raw Go signature knows (variadicness) — or issues to
// report. A non-empty issue list means the binding failed: the member
// keeps no override and call sites fall back to the declared
// signature alone.
//
// Sources that do not implement it leave extern entries checked
// against their declared signature with no Go-side validation.
type ExternSource interface {
	BindExtern(sym *resolve.Symbol, decl Signature) (Signature, []ExternIssue)
}

// InterfaceSource checks concrete-to-Go-interface assignments at expression
// boundaries. It never participates in invariant type unification.
type InterfaceSource interface {
	InterfaceAssignable(from, to types.Type) bool
}

// InterfaceAssignabilitySource is an optional extension for positions
// where undecided must stay distinct from disproven. Type-test
// implementability is such a position: an instantiated named Go type
// whose type arguments cannot all be reconstructed is unproven, while a
// fully reconstructed one has an exact go/types verdict.
type InterfaceAssignabilitySource interface {
	GoInterfaceAssignable(from, to types.Type) (decided, assignable bool)
}

// InterfaceMethodSource is an optional extension: the methods a Go
// interface type requires, so a Gom type's declared @method set can
// be tested for conformance (decisions/2026-11-21-go-iface-impl).
type InterfaceMethodSource interface {
	InterfaceMethods(t types.Type) ([]InterfaceMethod, bool)
}

// InterfaceKindSource is an optional extension: whether a type's Go
// representation is an interface — a coarser oracle than
// InterfaceMethods, which fails on interfaces whose method
// signatures mention unmappable types.
type InterfaceKindSource interface {
	GoInterface(t types.Type) bool
}

// PointerUnderlyingSource is an optional extension: whether a named Go
// type's underlying type is a pointer. The checker only rejects on a
// positive answer; a missing oracle leaves the shape unproven rather
// than rejecting a valid named receiver underlying.
type PointerUnderlyingSource interface {
	GoUnderlyingIsPointer(t types.Type) bool
}

// GomMethodSource is an optional extension: the Go methods an
// imported Gom type declares — the importer's view of the method
// table the home package's checker holds in memory.
type GomMethodSource interface {
	GomMethodsOf(t *types.Con) ([]GomMethod, bool)
}

// FuncNSource answers which `Go.FuncN` a method-less named func
// type's `*types.Go` handle reads as at a signature boundary —
// `context.CancelFunc` → `Go.Func0`. The checker needs the
// equivalence where a handle-typed value meets a FuncN position
// (or vice versa): both are assignable spellings of one Go type.
type FuncNSource interface {
	// FuncNOfNamed reports the FuncN the named behind t — a
	// *types.Go handle — maps to, or ok=false for a method-bearing
	// or non-func named and anything else.
	FuncNOfNamed(t types.Type) (types.Type, bool)
}

// CollectionSource answers which raw unnamed collection type a named
// Go slice/map type is assignable with — `sort.Float64Slice` reads as
// `Go.Slice Float` and `net/http.Header` as
// `Go.Map String (Go.Slice String)` at a value position. Unlike the
// func-handle oracle, methods do not exclude the named collection:
// collection types are data representations whose method sets are part
// of the explicitly expected named type.
type CollectionSource interface {
	// CollectionOfNamed reports the raw `Go.Slice`/`Go.Map` spelling
	// of the named collection behind t, or ok=false for a non-collection
	// named type, a generic instantiation the source cannot reconstruct,
	// and anything else.
	CollectionOfNamed(t types.Type) (types.Type, bool)
}

// FieldSource exposes exported Go struct selectors and their raw Go types.
type FieldSource interface {
	FieldOf(recv types.Type, name string) (*resolve.Symbol, Signature, types.Type, bool)
}

// ComparableSource answers the emitted-representation comparability
// of a type the checker cannot judge on its own — the Go named types
// behind *types.Go handles — for the generic-call constraint check
// (spec section 8.5: type arguments of a `comparable` parameter must
// be comparable in the generated Go).
type ComparableSource interface {
	// GoComparable reports whether t's Go representation satisfies
	// `comparable`. Only *types.Go handles reach it; a source answers
	// false for anything it does not know.
	GoComparable(t types.Type) bool
}

// ConvertSource answers whether a `Go.conv e : T` pair is a legal Go
// conversion — spec section 8.4 checks explicit conversions against
// Go's own rules, which need the go/types data behind *types.Go
// handles. Sources that do not implement it leave the checker's
// shape-level fallback in charge.
type ConvertSource interface {
	// GoConvertible reports decided=true when the source can judge
	// the pair — both sides map to a Go boundary type, or one side
	// is a Gom-only shape that can never be a Go conversion — and
	// ok is the verdict. decided=false leaves the pair unproven
	// (an unmappable Go view such as an instantiated type with an
	// unmappable type argument or a function type) and the checker's own
	// rule applies.
	GoConvertible(from, to types.Type) (decided, ok bool)
}

// UnderlyingSource exposes the underlying basic kind of a named Go
// type — knowledge a *types.Go handle hides behind its NamedRef, so
// only the go/types oracle can answer it. The literal range judgment
// consults it for `Go.conv` operands: the emitted `T(lit)` is a
// constant conversion at T, and a named target's own width —
// os.FileMode's uint32, time.Duration's int64 — is what bounds the
// literal, not the literal's Gom-facing type.
type UnderlyingSource interface {
	// GoUnderlyingKind reports the go/types basic kind of the
	// underlying type of the named Go type behind t, a *types.Go
	// handle. ok is false for a non-Go type, an instantiated or
	// unknown handle, and a non-basic underlying — the literal
	// then judges at its own type.
	GoUnderlyingKind(t types.Type) (gotypes.BasicKind, bool)
}

func (c chain) BindExtern(sym *resolve.Symbol, decl Signature) (Signature, []ExternIssue) {
	for _, s := range c {
		if src, ok := s.(ExternSource); ok {
			if sig, issues := src.BindExtern(sym, decl); sig.Type != nil || len(issues) > 0 {
				return sig, issues
			}
		}
	}
	return Signature{}, nil
}

func (c chain) InterfaceAssignable(from, to types.Type) bool {
	for _, s := range c {
		if src, ok := s.(InterfaceSource); ok && src.InterfaceAssignable(from, to) {
			return true
		}
	}
	return false
}

func (c chain) GoInterfaceAssignable(from, to types.Type) (bool, bool) {
	for _, s := range c {
		if src, ok := s.(InterfaceAssignabilitySource); ok {
			if decided, assignable := src.GoInterfaceAssignable(from, to); decided {
				return true, assignable
			}
		}
	}
	return false, false
}

func (c chain) GoInterface(t types.Type) bool {
	for _, s := range c {
		if src, ok := s.(InterfaceKindSource); ok {
			return src.GoInterface(t)
		}
	}
	return false
}

func (c chain) GoUnderlyingIsPointer(t types.Type) bool {
	for _, s := range c {
		if src, ok := s.(PointerUnderlyingSource); ok && src.GoUnderlyingIsPointer(t) {
			return true
		}
	}
	return false
}

func (c chain) InterfaceMethods(t types.Type) ([]InterfaceMethod, bool) {
	for _, s := range c {
		if src, ok := s.(InterfaceMethodSource); ok {
			if ms, ok := src.InterfaceMethods(t); ok {
				return ms, true
			}
		}
	}
	return nil, false
}

func (c chain) GomMethodsOf(t *types.Con) ([]GomMethod, bool) {
	for _, s := range c {
		if src, ok := s.(GomMethodSource); ok {
			if ms, ok := src.GomMethodsOf(t); ok {
				return ms, true
			}
		}
	}
	return nil, false
}

func (c chain) FuncNOfNamed(t types.Type) (types.Type, bool) {
	for _, s := range c {
		if src, ok := s.(FuncNSource); ok {
			if fn, ok2 := src.FuncNOfNamed(t); ok2 {
				return fn, true
			}
		}
	}
	return nil, false
}

func (c chain) CollectionOfNamed(t types.Type) (types.Type, bool) {
	for _, s := range c {
		if src, ok := s.(CollectionSource); ok {
			if raw, ok2 := src.CollectionOfNamed(t); ok2 {
				return raw, true
			}
		}
	}
	return nil, false
}

func (c chain) FieldOf(recv types.Type, name string) (*resolve.Symbol, Signature, types.Type, bool) {
	for _, s := range c {
		if src, ok := s.(FieldSource); ok {
			if sym, sig, raw, found := src.FieldOf(recv, name); found {
				return sym, sig, raw, true
			}
		}
	}
	return nil, Signature{}, nil, false
}

func (c chain) GoComparable(t types.Type) bool {
	for _, s := range c {
		if src, ok := s.(ComparableSource); ok && src.GoComparable(t) {
			return true
		}
	}
	return false
}

// GoSatisfies forwards the optional GoConstraintSource protocol
// through the chain — the first implementing source answers for
// all widened constraints (it is the source that mapped them).
func (c chain) GoSatisfies(targs []types.Type, i int, con GoConstraint) GoVerdict {
	for _, s := range c {
		if src, ok := s.(GoConstraintSource); ok {
			return src.GoSatisfies(targs, i, con)
		}
	}
	return GoVerdictNo
}

// GoConstraintTermType forwards the optional GoConstraintTermSource
// protocol through the chain — the first implementing source owns the
// constraint spelling it mapped.
func (c chain) GoConstraintTermType(targs []types.Type, term GoUnionTerm) (types.Type, bool, bool) {
	for _, s := range c {
		if src, ok := s.(GoConstraintTermSource); ok {
			return src.GoConstraintTermType(targs, term)
		}
	}
	return nil, false, false
}

// GoConvertible forwards the optional ConvertSource protocol through
// the chain — the first source that can decide the pair wins.
func (c chain) GoConvertible(from, to types.Type) (bool, bool) {
	for _, s := range c {
		if src, ok := s.(ConvertSource); ok {
			if decided, ok := src.GoConvertible(from, to); decided {
				return true, ok
			}
		}
	}
	return false, false
}

// GoUnderlyingKind forwards the optional UnderlyingSource protocol
// through the chain — the first source that knows the handle wins.
func (c chain) GoUnderlyingKind(t types.Type) (gotypes.BasicKind, bool) {
	for _, s := range c {
		if src, ok := s.(UnderlyingSource); ok {
			if k, ok := src.GoUnderlyingKind(t); ok {
				return k, true
			}
		}
	}
	return gotypes.Invalid, false
}

// NilableGoRef and NilableUnderlying forward the optional
// NilableSource protocol through the chain — the first source that
// implements it and knows the ref answers.
func (c chain) NilableGoRef(ref types.NamedRef) bool {
	for _, s := range c {
		if src, ok := s.(NilableSource); ok {
			if src.NilableGoRef(ref) {
				return true
			}
		}
	}
	return false
}

func (c chain) NilableUnderlying(ref types.NamedRef) bool {
	for _, s := range c {
		if src, ok := s.(NilableSource); ok {
			if src.NilableUnderlying(ref) {
				return true
			}
		}
	}
	return false
}

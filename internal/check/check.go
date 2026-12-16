package check

import (
	"fmt"
	"strings"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
)

// Check type-checks a resolved file and produces the typed AST —
// phase 4 of the pipeline (docs/design.md section 2). The returned
// file is always non-nil; when the diagnostic list contains errors the
// tree is a best-effort recovery (error sites carry metas), and later
// phases must not consume it.
//
// P2-1 adds Hindley–Milner let-polymorphism on top of the P1 shape:
// declared annotations are still authoritative, but a top-level `let`
// whose right-hand side is a syntactic value (the adopted value
// restriction — decisions/2026-11-01-value-restriction.md)
// generalizes its unsolved metas into rigid type parameters, and a
// use of a generalized binding instantiates them with fresh metas.
// The generalized binding lowers as a generic Go declaration
// (decisions/2026-11-02-let-polymorphism-emission.md): a lambda lets
// become a `func` with type parameters, other values become niladic
// generic thunks. Metas that may not generalize — shared with the
// environment, constrained, or recovery artifacts — still report
// E0407.
//
// src supplies the signatures of symbols the file does not declare
// (imported members, Go functions and methods); it may be nil. The
// checker itself knows the builtin scope (the Option/Result
// constructors, assert, assert_eq, todo).
func Check(res *resolve.Resolved, src SignatureSource) (*File, diag.List) {
	bv := &builtinTVar{}
	c := &checker{
		res:         res,
		src:         src,
		vals:        map[*resolve.Symbol]types.Type{},
		externBound: map[*resolve.Symbol]Signature{},
		referenced:  map[*resolve.Symbol]bool{},
		sigScope:    map[*resolve.Symbol]*tscope{},
		thunks:      map[*resolve.Symbol]bool{},
		typeTables: typeTables{
			tyCons:      map[conKey]*typeInfo{},
			tyBySym:     map[*resolve.Symbol]*typeInfo{},
			ctors:       map[*resolve.Symbol]*variantInfo{},
			fieldSyms:   map[*resolve.Symbol]*fieldInfo{},
			foreignRecs: map[conKey]*typeInfo{},
		},
		inferenceState:  inferenceState{metas: map[*types.Meta]*metaRec{}},
		builtins:        builtinSigs(bv),
		adoptedAnnVars:  map[*types.Var]bool{},
		reportedUnbound: map[*types.Var]bool{},
	}
	c.layouts = res.Layouts
	if len(c.layouts) == 0 && res.File != nil && res.File.Layout != nil {
		c.layouts = map[string]*syntax.Layout{res.File.Sp.File: res.File.Layout}
	}
	c.registerBuiltinTypes(bv)
	c.registerTypeDecls(res.File.Decls)
	if ts, ok := src.(TypeDeclSource); ok {
		if st, ok := src.(ScopedTypeDeclSource); ok {
			// File-local imports: the merged decls of a multi-file
			// package still scope foreign record literals to the
			// file's own import closure — a sibling file's imports
			// must not nominate record owners here.
			c.fileVis = map[string]map[conKey]bool{}
			var all []*TypeDecl
			for f, roots := range c.importRootsByFile(res) {
				decls := st.TypeDeclsFor(roots)
				vis := map[conKey]bool{}
				for _, d := range decls {
					if d != nil && d.Sym != nil {
						vis[conKey{qual: d.Sym.Package, name: d.Sym.Name}] = true
					}
				}
				c.fileVis[f] = vis
				all = append(all, decls...)
			}
			c.registerForeignTypes(all)
		} else {
			c.registerForeignTypes(ts.TypeDecls())
		}
	}
	c.resolveTypeBodies(res.File.Decls)
	c.checkRecordCycles()
	c.registerValueDecls(res.File.Decls)
	c.checkDecls(res.File.Decls)
	c.finalize()
	c.checkLambdaAnnScopes()
	c.checkTopLevelLetScopes()
	c.checkInstantiationCycles()
	c.validateGoGenerics()
	c.validateNils()
	c.checkScopeEscape()
	c.lintMutableSharing()
	c.lintDiscardedFunc()
	c.analyzeTestContexts()
	c.addSelectorZeroArgUnitNotes()
	c.addNegativeAssertEqNotes()

	f := &File{Sp: res.File.Sp, TestOnly: res.File.TestOnly}
	if res.File.Package != nil {
		f.Package = res.File.Package.Name
		f.PkgSp = res.File.Package.Sp
	}
	f.Imports = c.imports
	f.Decls = c.decls
	return f, c.diags
}

// untypedMeta returns a meta the checker deliberately never records —
// the type of a non-value position (a module name used as a select
// receiver). It is kept off c.metas so finalize does not ask for an
// annotation it can never receive.
func (c *checker) untypedMeta() types.Type {
	return &types.Meta{ID: -1}
}

// pos supplies a fallback span for diagnostics whose natural site is
// positionless — a meta created away from the source (an implicit
// test-boundary result, a recovered unknown) still gets reported
// somewhere readable rather than at offset 0. The file's own span is
// the least surprising such site.
func (c *checker) pos(sp diag.Span) diag.Span {
	if sp.IsZero() && c.res != nil && c.res.File != nil {
		return c.res.File.Sp
	}
	return sp
}

// noteMismatchAt adds note to the most recent E0401 at sp. Targeted
// parse-shape hints are attached only after the underlying type error
// has actually been reported; when recovery suppresses that mismatch
// there is no orphaned hint.
func (c *checker) noteMismatchAt(sp diag.Span, note string) {
	for i := len(c.diags) - 1; i >= 0; i-- {
		if c.diags[i].Code == "E0401" && c.diags[i].Span == sp {
			c.diags[i] = c.diags[i].AddNote(note)
			return
		}
	}
}

// addSelectorZeroArgUnitNotes attaches the selector application hint
// after inference has settled. The exact surface shape was recognized
// when the over-application was checked; only the zero-argument-function
// judgment is repeated here because conformance may wrap the selector in
// an Ascribe and a deferred receiver may leave its type as a meta during
// the first pass.
func (c *checker) addSelectorZeroArgUnitNotes() {
	for _, h := range c.pendingSelectorHints {
		if h.value == nil {
			continue
		}
		v := h.value
		for {
			as, ok := v.(*Ascribe)
			if !ok {
				break
			}
			v = as.X
		}
		vt := v.Type()
		if me, ok := v.(*MemberExpr); ok {
			if rt, deferred := c.resolvedMemberTypes[me]; deferred {
				if rt == nil {
					continue
				}
				vt = rt
			}
		}
		ft, ok := types.Chase(vt).(*types.Func)
		if !ok || len(ft.Params) != 0 {
			continue
		}
		c.noteMismatchAt(h.sp, h.note)
	}
}

// addNegativeAssertEqNotes attaches the negative-literal hint after
// inference has settled. The exact shape is a subtraction whose left
// operand is a partial builtin assert_eq application and whose right
// operand is a positive numeric literal: `assert_eq x -1`. During the
// first operator check the partial application's type may still be a
// meta, so judging there would miss the shape; the typed tree preserves
// the parse while Chase sees the final function type.
func (c *checker) addNegativeAssertEqNotes() {
	for _, d := range c.decls {
		WalkDecl(d, func(e Expr) {
			b, ok := e.(*Binary)
			if !ok || b.Op != syntax.BinSub {
				return
			}
			app, ok := b.X.(*Apply)
			if !ok {
				return
			}
			sym := exprSymbol(app.Fn)
			if sym == nil || sym.Kind != resolve.KindBuiltin || sym.Name != "assert_eq" {
				return
			}
			if _, ok := types.Chase(b.X.Type()).(*types.Func); !ok {
				return
			}
			lit, ok := b.Y.(*Lit)
			if !ok || (lit.Kind != syntax.LitInt && lit.Kind != syntax.LitFloat) {
				return
			}
			neg := "-" + lit.Text
			note := fmt.Sprintf("`assert_eq x %s` parses as binary subtraction from the partial application `assert_eq x`; write a negative argument as `(%s)`", neg, neg)
			c.noteMismatchAt(b.Span(), note)
		})
	}
}

// typeTables groups the declaration-side lookup tables. They are
// initialized before expression checking and then treated as mostly
// read-only indexes into declared and visible types.
type typeTables struct {
	// The type-declaration tables.
	tyCons    map[conKey]*typeInfo          // declared + builtin types by identity
	tyBySym   map[*resolve.Symbol]*typeInfo // declared types by symbol
	ctors     map[*resolve.Symbol]*variantInfo
	fieldSyms map[*resolve.Symbol]*fieldInfo // record/variant fields by symbol
	records   []*typeInfo                    // record types, for literal resolution
	// foreignRecs holds record types that arrived through imports,
	// keyed by identity — recordByFields admits a candidate only
	// when the literal's file's import closure (fileVis) names it.
	// fileVis stays nil for unscoped sources: their foreign
	// records are visible to every file.
	foreignRecs map[conKey]*typeInfo
	fileVis     map[string]map[conKey]bool

	// methods records each own-package record type's declared
	// @method set for Go-interface conformance checks
	// (docs/decisions/2026-11-21-go-iface-impl.md).
	methods map[conKey][]GomMethod
}

// inferenceState groups the checker-owned unification variables and
// their fresh-name counters. Speculative unification may add and then
// remove entries here, so keeping them together makes that ownership
// explicit.
type inferenceState struct {
	// metas records every unification variable with its constraints.
	metas    map[*types.Meta]*metaRec
	nextMeta int
	nextVar  int
}

// pipeState groups the transient expectation state used while pipe
// checking speculatively propagates a result shape into a callee.
type pipeState struct {
	// wantFailureSink, when non-nil, receives the final expression of
	// each checkExpr whose trailing conformance failed. Pipe checking
	// installs it for one operand so pipeCall can distinguish an actual
	// seed failure from a type merely left different by successful
	// conformance (for example label introduction inside a record).
	wantFailureSink map[Expr]bool

	// pipeApplyExpectation is a soft result expectation for the next
	// application checked as a pipe callee. Unlike want it is used only
	// for speculative record-context propagation: the pipe's own result
	// may still cross the List/Go.Slice boundary after the callee's
	// residual type is known.
	pipeApplyExpectation types.Type
	// pipeApplyBoundary marks pipeApplyExpectation as a pipe-result hint,
	// so speculative propagation may try the producer-side List shape for
	// a Go.Slice expectation. Ordinary applications do not get that retry.
	pipeApplyBoundary bool
}

// resultTaintState groups the memo and in-flight set used by the
// conservative result-taint analysis.
type resultTaintState struct {
	// resultTaintMemo caches resultTaintOf answers; taintDoing is
	// the in-flight set that bottoms out mutually recursive
	// callees conservatively.
	resultTaintMemo  map[*resolve.Symbol][]bool
	resultTaintDoing map[*resolve.Symbol]bool
}

// deferredState groups the provisional nodes revisited during finalize.
// Each queue has a distinct owner and lifetime, but all are checker-local
// retry state rather than part of the typed AST.
type deferredState struct {
	// pendingSels are member selections deferred on an unresolved
	// receiver type — `0.f` waits for the literal's numeric default,
	// `x.f` for the meta the use site pins. finalize revisits them
	// once the receiver is known (or asks for its annotation).
	pendingSels []*MemberExpr

	// selDone marks the deferred selections already resolved (or
	// failed) — revisitSelects runs once per finalize round, so the
	// mark lives on the checker, not the call.
	selDone map[*MemberExpr]bool

	// pendingApplies are applications whose callee is one of the
	// deferred member selections above: `x.M(args)` cannot pick the
	// calling convention (curried Gom vs Go tuple) until `.M`'s
	// owner is known, so the arguments check provisionally and the
	// replay runs when the member resolves — or under the Gom rule
	// at finalize's end when the receiver never does.
	pendingApplies []*pendingApply

	// pendingAssigns are field assignments `x.F = v` whose target
	// selection deferred on an unresolved receiver meta — the write
	// is admitted provisionally and revisitSelects validates the
	// resolved shape (or rejects it with E0511) once the member
	// settles.
	pendingAssigns []*assignTarget

	// assignDone marks the deferred field assignments already
	// completed — same multi-round revisit lifetime as selDone.
	assignDone map[*assignTarget]bool

	// pendingIters are `for` loops whose iterable's type waits on a
	// deferred member or call — `for v in f a` where `f` is an alias
	// of a member that has not resolved. Binding `List elem` at
	// check time would pin the pending result meta before the
	// member's real signature (View, Slice, channel) arrives, so the
	// element meta is minted provisionally and finishIters
	// reconciles it once the iterable settles at finalize.
	pendingIters []*pendingIter

	// pendingIfaces keep numeric and selector inference independent of interface assignment.
	pendingIfaces []*Ascribe
	// pendingIfaceFrom carries the let/return annotation span that
	// introduced each deferred interface expectation. revisitInterfaces
	// runs after conformExprAt has restored the transient context.
	pendingIfaceFrom map[*Ascribe]diag.Span

	// pendingDivs are `/` and `%` nodes whose right operand folded
	// to a constant zero — candidates for E0414. Whether the
	// diagnostic fires depends on the operand type (an integer
	// division by a constant zero is always invalid, a Float one
	// only when the dividend is constant too), and an unresolved
	// operand meta makes that undecidable until finalize's default
	// pass has run — `x / 0` judged under a meta that later binds
	// Float is the IEEE division Go allows.
	pendingDivs []*Binary

	// pendingGens are the use sites of generic Go callees — each
	// records the signature and the type arguments (metas) that
	// instantiate produced, in declared TypeParams order. Once
	// inference finishes, validateGoGenerics checks each solved type
	// argument against its Go constraint (spec section 8.5).
	pendingGens []*genericUse

	// pendingConvs are `Go.conv e : T` sites whose operand type was
	// still a meta at ascription time — a numeric literal before its
	// Int default binds. finalize rechecks the conversion once the
	// meta solves (spec 8.4: the pair obeys Go's conversion rules).
	pendingConvs []*pendingConv

	// pendingNils are `Go.nil ()` sites whose result meta carries a
	// nil-ability obligation — validateNils judges each solved type
	// after inference (decision 2026-11-23-nil-spelling).
	pendingNils []*pendingNil

	// pendingSelectorHints are exact `f x.M ()` application shapes whose
	// zero-argument-function judgment waits for inference. The first
	// argument can still carry a meta, or a compiler-inserted conversion
	// wrapper, when the outer over-application is checked.
	pendingSelectorHints []*selectorZeroArgUnitHint
	// resolvedMemberTypes keeps the member type a deferred selection
	// actually resolved to. The MemberExpr's own type is a standing meta
	// that a use site may already have pinned to a conflicting type, so
	// post-inference parse-shape hints must not read it as the member's
	// signature.
	resolvedMemberTypes map[*MemberExpr]types.Type

	// pendingLits are the integer and float literals (expressions and
	// patterns) whose range judgment waits for their metas to solve or
	// default — the same post-default moment as revisitDivs and
	// revisitConvs. A literal's emitted Go spelling must convert at
	// its static type (spec 3.3): `let n : Int32 = 3000000000` would
	// render `var n int32 = 3000000000`, which cannot build (E0417;
	// decisions/2026-11-05-int-literal-range-check).
	pendingLits []*pendingLit
	// pendingLitOf indexes pendingLits by node so the enclosing forms
	// that change the judgment — a direct unary `-` or a direct
	// `Go.conv` target — can annotate the literal they wrap.
	pendingLitOf map[*Lit]*pendingLit
}

// checker is the per-file state of the type checker.
type checker struct {
	typeTables
	inferenceState
	pipeState
	resultTaintState
	deferredState

	res     *resolve.Resolved
	src     SignatureSource
	layouts map[string]*syntax.Layout

	// expectedFrom is the annotation span active for the final
	// conformance of one expression; mismatch turns it into a
	// secondary diagnostic label.
	expectedFrom diag.Span

	// collectionCtx is the stack of named/raw collection conversions
	// currently being compared structurally. It is diagnostic context
	// only — conversion semantics remain in the unify expansion itself.
	collectionCtx []collectionConversionCtx

	diags diag.List

	// vals maps every value-level symbol — top-level functions,
	// constructors, let-bound names, parameters, pattern variables —
	// to its type. Identity is the symbol pointer; symbols not
	// declared in this file resolve through src and the builtins.
	vals map[*resolve.Symbol]types.Type

	// externBound maps an `extern` fn's symbol to the signature the
	// SignatureSource bound it with — the declared Gom-facing type
	// plus the raw Go signature's facts (variadicness) — when
	// binding succeeded. It shadows vals (the declared signature)
	// in sigOf so call sites see the same view lowering emits for.
	externBound map[*resolve.Symbol]Signature

	// referenced records the value-level symbols a use site consumed
	// — every valOf call for a known symbol sets it. checkLetDecl
	// consults it to decide whether the pre-registered meta of a
	// top-level `let` pattern already carries constraints from an
	// earlier (forward) reference, in which case the binding cannot
	// generalize: the earlier use recorded a monomorphic shape.
	referenced map[*resolve.Symbol]bool

	// monomorphicLets need a scope check after all declarations have
	// solved their metas: a later generic use may bind an ordinary
	// top-level let to variables owned by another declaration.
	monomorphicLets []Pat

	// lambdaAnnScopes are the rigid-variable scopes lambda parameter
	// annotations minted (`fn (x: a) -> ...`). A variable in one is
	// bound either by an enclosing signature — resolved through the
	// scope chain, so not owned by the lambda scope — or by a
	// top-level let's generalization adopting it into TypeParams;
	// anything left has no quantifier and reports E0412 at finalize.
	lambdaAnnScopes []lambdaAnnScope

	// noLabelIntro disables unifyFunc's unlabeled→labeled
	// introduction while set — the synthesized `argT -> res` unify
	// of conformCallee is application, not type equality, and a
	// labeled callee parameter must not lend its label to a
	// positional argument through it (spec section 2 rule 3).
	noLabelIntro bool

	// adoptedAnnVars are the rigid variables a binding's
	// generalization adopted — the `a` of `let f = fn (x: a) -> x`.
	adoptedAnnVars map[*types.Var]bool
	// reportedUnbound dedupes E0412 between the lambda-scope check
	// and the monomorphic-let check when both cover one variable.
	reportedUnbound map[*types.Var]bool

	// builtins are the signatures known without a source, keyed by
	// name (Option/Result constructors and compiler-provided
	// functions).
	builtins map[string]Signature

	// seenShadow deduplicates the E0415 a foreign/builtin signature
	// reports per use site — a lookup may run twice for one use.
	seenShadow map[shadowKey]bool

	// bounds is the escape-boundary stack for `try` — innermost last.
	bounds  []boundary
	goDepth int

	// goParamWants is the set of want-types currently standing as a
	// Go-call parameter type — the boundary the implicit channel
	// direction conversion of spec section 10.2 applies to. It is
	// keyed by the parameter's type object: checkExpr propagates the
	// same object into the nested positions (block tails, if/match
	// arms, select arms) that share the parameter's want, so the
	// conversion stays scoped to exactly the wants a Go signature
	// declared — a nested Gom call's own parameter types are never
	// registered and keep the explicit-conversion rule.
	goParamWants map[types.Type]bool

	// inTest marks checking inside a `test` declaration's body;
	// inTestHelper marks a test-only function body. assert and
	// assert_eq may appear in either (the helper receives the caller's
	// hidden test context), while snapshot stays test-block-only
	// because its namespace is the enclosing test declaration. Both
	// flags are syntactic: a lambda nested in either context still
	// captures the same generated context.
	inTest       bool
	inTestHelper bool

	// curTScope is the rigid-variable scope of the signature whose
	// body is being checked — a nested annotation (a local `let`'s
	// type, a lambda parameter, an ascription) resolves a type
	// variable by name through it, so `let y : List a` inside
	// `fn f (xs: List a)` refers to f's `a`. Nil at top level.
	curTScope *tscope
	// sigScope records each declared signature's tscope so the body
	// checker can set curTScope to it.
	sigScope map[*resolve.Symbol]*tscope

	// thunks records the symbols checkLetDecl flipped to a
	// generalized value-let — their `() -> T` signature is a thunk,
	// and valOf types a reference at the value T rather than the
	// niladic function a declared `fn f () -> T` would keep.
	thunks map[*resolve.Symbol]bool

	// errMethod is the synthetic symbol for `GoError.Error` —
	// created on first use by goErrMethodSym.
	errMethod *resolve.Symbol

	imports []Import
	decls   []Decl
}

// pendingLit is one integer or float literal awaiting its range
// judgment. The judgment's type is the literal's own solved type —
// overridden by conv when the literal is the direct operand of a
// `Go.conv` (the emitted `T(lit)` is a constant conversion to T) —
// and the judged value carries the sign when neg is set: a direct
// unary `-` folds into the emitted constant exactly once, so
// `-9223372036854775808` is in range at Int64 while the bare
// literal is not. pat literals spell their sign in the text.
type pendingLit struct {
	lit  *Lit
	pat  *LitPat
	neg  bool
	conv types.Type
}

// pendingConv is a `Go.conv e : T` the first pass could not judge —
// x's type was an unsolved meta. The recheck reports E0507 for a
// solved pair Go's conversion rules reject.
type pendingConv struct {
	x  Expr
	to types.Type
	sp diag.Span
	// tryAs marks a `Go.try_as` site (re-checked with checkTryAs)
	// instead of a `Go.conv` site (checkConv).
	tryAs bool
}

// genericUse is one use of a generic Go callee: the reference span
// and the type arguments instantiate produced — parallel to
// sig.TypeParams and sig.GoConstraints.
type genericUse struct {
	sym   *resolve.Symbol
	sig   Signature
	targs []types.Type
	sp    diag.Span
}

// validateGoGenerics runs after inference settles: every recorded
// use of a generic Go callee has its type arguments solved, so each
// constrained parameter's argument is judged on its emitted Go
// representation (spec section 8.5): `comparable` is checked
// structurally by the checker, the widened structural shapes
// (`~[]E`, `~map[K]V`, concrete-term unions) delegate to the
// GoConstraintSource oracle. An unsolved argument's E0407 already
// stands — the constraint check skips it rather than pile on.
func (c *checker) validateGoGenerics() {
	for _, use := range c.pendingGens {
		for i, gc := range use.sig.GoConstraints {
			if i >= len(use.targs) || gc.Kind == GoConstraintAny {
				continue
			}
			targ := types.Chase(use.targs[i])
			if _, unsolved := targ.(*types.Meta); unsolved {
				continue
			}
			var ok bool
			var desc string
			switch gc.Kind {
			case GoConstraintComparable:
				ok = c.goReprComparable(targ)
				desc = "comparable"
			case GoConstraintSlice, GoConstraintMap, GoConstraintUnion:
				// A cross-parameter shape is undecided while one
				// of its operands is still unsolved — the E0407
				// on that argument already stands.
				operands := []int{gc.Elem}
				if gc.Kind == GoConstraintMap {
					operands = []int{gc.Key, gc.Val}
				} else if gc.Kind == GoConstraintUnion {
					operands = nil
				}
				pending := false
				for _, j := range operands {
					if j < 0 || j >= len(use.targs) {
						pending = true
						break
					}
					if _, unsolved := types.Chase(use.targs[j]).(*types.Meta); unsolved {
						pending = true
						break
					}
				}
				if pending {
					continue
				}
				if src, sok := c.src.(GoConstraintSource); sok {
					switch src.GoSatisfies(use.targs, i, gc) {
					case GoVerdictYes:
						ok = true
					case GoVerdictUnproven:
						// The boundary could not map the argument —
						// a declared Gom element inside the slice
						// or map. Judge the element pair Gom-side
						// (decision 2026-11-23-goslice-gom-elem).
						ok = c.goSatisfiesGomElems(use.targs, i, gc)
					}
				}
				desc = gc.Desc
			default:
				continue
			}
			if ok {
				continue
			}
			param := "?"
			if i < len(use.sig.TypeParams) {
				param = use.sig.TypeParams[i].Name
			}
			callee := use.sym.Name
			if use.sym.Surface != "" {
				callee = use.sym.Surface
			}
			targS := types.Display(targ, metaNamer())
			c.diags.Add(diag.Error("E0508",
				fmt.Sprintf("type argument `%s` does not satisfy the `%s` constraint of `%s`'s type parameter `%s`",
					targS, desc, callee, param)).
				At(use.sp).
				Set("argument", targS).
				Set("constraint", desc).
				Set("parameter", param))
		}
	}
}

// goSatisfiesGomElems is the Gom-side fallback for a `~[]E` or
// `~map[K]V` constraint whose argument the boundary oracle could not
// map — a `Go.Slice`/`Go.Map`/`List` carrying a declared Gom element.
// Within one generated package equal Gom types emit as the same Go
// type, so comparing the argument's element to the constraint's
// operand type argument by types.Equal is the same judgment the
// oracle's types.Identical makes when it can map both sides
// (decision 2026-11-23-goslice-gom-elem). Anything else — a union
// constraint, an argument with no slice/map shape — stays rejected.
func (c *checker) goSatisfiesGomElems(targs []types.Type, i int, gc GoConstraint) bool {
	elems := func(t types.Type) ([]types.Type, bool) {
		con, ok := types.Chase(t).(*types.Con)
		if !ok {
			return nil, false
		}
		switch {
		case con.Qual == "Go" && con.Name == "Slice" && len(con.Args) == 1:
			return con.Args[:1], true
		case con.Qual == "Go" && con.Name == "Map" && len(con.Args) == 2:
			return con.Args, true
		case con.Qual == "" && con.Name == "List" && len(con.Args) == 1 &&
			!c.shadowedBuiltin("List"):
			return con.Args[:1], true
		}
		return nil, false
	}
	pairEq := func(want []int) bool {
		got, ok := elems(targs[i])
		if !ok || len(got) != len(want) {
			return false
		}
		// The fallback exists for Gom-declared elements, the case
		// the boundary oracle cannot map — not to widen admission
		// for arbitrary unmapped shapes. Every operand must emit
		// honestly as a Go element (a tuple or function type has
		// no such reading) and at least one node must be a
		// declared type.
		var shape func(t types.Type) (decl, honest bool)
		shape = func(t types.Type) (bool, bool) {
			p := types.Chase(t)
			if _, ok := p.(*types.Go); ok {
				// A named Go type (time.Duration, sort.IntSlice)
				// emits verbatim — honest, though not a declared
				// Gom type.
				return false, true
			}
			con, ok := p.(*types.Con)
			if !ok {
				return false, false
			}
			if con.Qual != "" && con.Qual != "Go" {
				return true, true
			}
			if con.Qual == "" {
				if ti, d := c.tyCons[conKey{qual: "", name: con.Name}]; d && ti.sym != nil {
					return true, true
				}
			}
			decl := false
			for _, a := range con.Args {
				d, h := shape(a)
				if !h {
					return false, false
				}
				decl = decl || d
			}
			return decl, true
		}
		declared := false
		for _, el := range got {
			d, h := shape(el)
			if !h {
				return false
			}
			declared = declared || d
		}
		if !declared {
			return false
		}
		for k, j := range want {
			if j < 0 || j >= len(targs) ||
				!types.Equal(got[k], types.Chase(targs[j])) {
				return false
			}
		}
		return true
	}
	switch gc.Kind {
	case GoConstraintSlice:
		return pairEq([]int{gc.Elem})
	case GoConstraintMap:
		return pairEq([]int{gc.Key, gc.Val})
	case GoConstraintUnion:
		// A declared one-field record emits as the defined type
		// `type D F` — it satisfies an approx (`~X`) term exactly
		// when F's emitted underlying does, and never an exact
		// term (no Go constraint can name D). Peel to the field
		// and let the oracle judge the approx terms only
		// (decision 2026-11-24-onefield-record-tilde).
		peeled := c.definedUnderlying(targs[i])
		approx := !types.Equal(peeled, types.Chase(targs[i]))
		// The `Array` builtin renders the anonymous `[]A`, which
		// the boundary oracle cannot spell — rewriting it to
		// `Go.Slice` judges the same emitted type. For a direct
		// `Array` argument the full term set applies (the arg is
		// `[]A` itself, not a defined type); as a peeled field it
		// still feeds the approx-only terms below.
		if s := c.goSliceSpelling(peeled); s != nil {
			peeled = s
		} else if !approx {
			return false
		}
		if approx {
			var terms []GoUnionTerm
			for _, tm := range gc.Terms {
				if tm.Approx {
					terms = append(terms, tm)
				}
			}
			if len(terms) == 0 {
				return false
			}
			gc.Terms = terms
		}
		// The boundary mapper reads a builtin spelling as the
		// builtin even when the file redeclared the name — a
		// peeled spelling shadowing one would be misjudged, so
		// reject rather than delegate (the emitted call would
		// fail `go build`).
		if c.hasShadowedBuiltinSpelling(peeled) {
			return false
		}
		src, ok := c.src.(GoConstraintSource)
		if !ok {
			return false
		}
		peeledTargs := make([]types.Type, len(targs))
		copy(peeledTargs, targs)
		peeledTargs[i] = peeled
		return src.GoSatisfies(peeledTargs, i, gc) == GoVerdictYes
	default:
		return false
	}
}

// goSliceSpelling rewrites an `Array`-spelled type to the `Go.Slice`
// spelling it emits as — the boundary oracle has no `Array` case even
// though codegen renders `[]A`. Returns nil when t is not the
// (unshadowed) builtin `Array` constructor.
func (c *checker) goSliceSpelling(t types.Type) types.Type {
	con, ok := types.Chase(t).(*types.Con)
	if !ok || con.Qual != "" || con.Name != "Array" || len(con.Args) != 1 ||
		c.shadowedBuiltin("Array") {
		return nil
	}
	// An `Array` element can itself be an `Array` — `[][]A` needs
	// the same rewrite, or the inner Con reaches the boundary
	// oracle unmappable.
	arg := con.Args[0]
	if inner := c.goSliceSpelling(arg); inner != nil {
		arg = inner
	}
	return &types.Con{Qual: "Go", Name: "Slice", Args: []types.Type{arg}}
}

// hasShadowedBuiltinSpelling reports whether t spells a builtin
// constructor name the file redeclared — a spelling the boundary
// mapper would misread as the builtin.
func (c *checker) hasShadowedBuiltinSpelling(t types.Type) bool {
	switch t := types.Chase(t).(type) {
	case *types.Con:
		if t.Qual == "" && c.shadowedBuiltin(t.Name) {
			return true
		}
		for _, a := range t.Args {
			if c.hasShadowedBuiltinSpelling(a) {
				return true
			}
		}
	case *types.Func:
		ps, ret := flattenFunc(t)
		for _, p := range ps {
			if c.hasShadowedBuiltinSpelling(p.Type) {
				return true
			}
		}
		return c.hasShadowedBuiltinSpelling(ret)
	case *types.Tuple:
		for _, e := range t.Elems {
			if c.hasShadowedBuiltinSpelling(e) {
				return true
			}
		}
	case *types.Go, *types.Meta, *types.Var:
		// A Go-backed node carries no builtin constructor names;
		// a leftover meta or variable spells nothing yet.
		return false
	default:
		panic("unreachable")
	}
	return false
}

// pendingNil is one `Go.nil ()` application — the span it was
// written at and the fresh meta its result must solve to a nil-able
// type — or the same obligation a bare `Go.nil` reference's
// `Unit -> ?a` carries (an indirect call must not mint
// `rt.Nil[int32]()`).
type pendingNil struct {
	sp diag.Span
	m  *types.Meta
}

// isNilMeta reports whether m is a registered nil-obligation meta —
// the `any` slot of unify binds it (its only concrete reading),
// where an ordinary inference variable stays uncaptured.
func (c *checker) isNilMeta(m *types.Meta) bool {
	for _, u := range c.pendingNils {
		if u.m == m {
			return true
		}
	}
	return false
}

// validateNils reports E0513 for each `Go.nil ()` whose result type
// solved to a type that cannot hold nil — an Int, a record, a sum
// type. An unsolved meta already stands under E0407.
func (c *checker) validateNils() {
	for _, u := range c.pendingNils {
		t := types.Chase(u.m)
		if _, unsolved := t.(*types.Meta); unsolved {
			continue
		}
		if c.nilableType(t) {
			continue
		}
		c.diags.Add(diag.Error("E0513",
			fmt.Sprintf("`Go.nil` requires a nil-able type — `%s` cannot hold nil",
				types.Display(t, metaNamer()))).
			At(u.sp).
			Set("type", types.Display(t, metaNamer())))
	}
}

// goErrMethodSym returns the symbol standing for GoError's
// `Error() string` method — the one member the builtin `error`
// interface carries. It is minted once per file and registered in
// vals like an extern signature, so signature lookup, CallGo
// classification and member codegen treat it as an ordinary Go
// method. `e.Error` is a receiver-free `() -> String`.
func (c *checker) goErrMethodSym() *resolve.Symbol {
	if c.errMethod == nil {
		sym := &resolve.Symbol{
			Name:    "Error",
			Kind:    resolve.KindMethod,
			IsGo:    true,
			Package: "builtin",
		}
		c.errMethod = sym
		c.vals[sym] = types.Fn(types.String)
	}
	return c.errMethod
}

// boundary is one `try` escape target: the innermost enclosing
// function (a fn declaration, a lambda, or a test block). ret is the
// type `try` must agree on an error channel with — a declared return
// type for fn, a meta for lambdas and test blocks.
type boundary struct {
	ret     types.Type
	sp      diag.Span
	goDepth int
	kind    string // "fn", "lambda" or "test" — for messages
}

// declSym returns the symbol bound by a defining identifier, or a
// fabricated one when the Defs table has no entry — the checker stays
// total over resolver gaps rather than failing on a contract issue a
// diagnostic cannot describe.
func (c *checker) declSym(id *syntax.Ident, kind resolve.Kind) *resolve.Symbol {
	if id == nil {
		return nil
	}
	if sym := c.res.DefOf(id); sym != nil {
		return sym
	}
	return &resolve.Symbol{Name: id.Name, Kind: kind, Def: id}
}

// defSymAny returns Defs of the first non-nil ident that has one, else
// a fabricated field symbol named after whichever ident is present.
func (c *checker) defSymAny(a, b *syntax.Ident, kind resolve.Kind) *resolve.Symbol {
	for _, id := range []*syntax.Ident{a, b} {
		if id == nil {
			continue
		}
		if sym := c.res.DefOf(id); sym != nil {
			return sym
		}
	}
	return c.declSym(a, kind)
}

// useSym returns the symbol an identifier in reference position refers
// to, or nil when unbound (the resolver reports the undefined name).
func (c *checker) useSym(id *syntax.Ident) *resolve.Symbol {
	if id == nil {
		return nil
	}
	return c.res.UseOf(id)
}

// sigOf returns the signature of a symbol the file does not declare:
// the declaration environment first (declared fns, lets, constructors),
// then the SignatureSource, then the builtin table keyed by name.
// The returned signature's type may contain rigid variables; callers
// instantiate per use.
//
// Foreign and builtin signatures spell builtin types unqualified —
// in a file declaring `type Result` those spellings resolve to the
// file-local declaration, which the callee does not produce, so the
// lookup reports E0415 (sp is the use site).
func (c *checker) sigOf(sym *resolve.Symbol, sp diag.Span) (Signature, bool) {
	if sig, ok := c.externBound[sym]; ok {
		// A bound extern overrides its own declared signature —
		// the bound one carries the Go signature's variadicness.
		return sig, true
	}
	if t, ok := c.vals[sym]; ok {
		// vals keeps the declared (unflattened) shape for fns, so the
		// declared arity is recoverable from the type itself.
		return Signature{Type: t}, true
	}
	if c.src != nil {
		if sig, ok := c.src.SignatureOf(sym); ok {
			c.shadowedSigDiag(sym, sp, sig.Type)
			return sig, true
		}
	}
	// The builtin table is keyed by name alone; only builtin-scope
	// symbols (Package == "") may match it — a foreign `Some` or
	// `assert` is an ordinary imported name.
	if sym.Package == "" {
		if sig, ok := c.builtins[sym.Name]; ok {
			c.shadowedSigDiag(sym, sp, sig.Type)
			return sig, true
		}
	}
	return Signature{}, false
}

// valOf returns the type a symbol denotes at a use site — its
// declared or external signature instantiated with fresh metas —
// together with the instantiation arguments (nil for monomorphic or
// locally bound types). Unknown symbols get a fresh meta (the
// resolver's E0201 covers the cause).
//
// Instantiation applies only to symbols whose signature quantifies
// its type variables — declared fns, constructors, builtins, methods,
// anything the SignatureSource supplies, and generalized top-level
// lets (P2-1: `let id = fn x -> x` binds `a` as a rigid variable, so
// each use gets fresh metas). A local value binding (KindVar: a
// lambda parameter, a pattern variable, a block-level let) is
// different: the `a` in its declared type is the enclosing
// declaration's rigid variable, shared by every use of the binding.
// Returning it as-is lets a constraint the body places on `x : a` —
// like `x + 1` — reach the declared `a` itself instead of evaporating
// into a fresh meta.
//
// valOf also marks the symbol referenced: a top-level let-bound name
// consumed before its own declaration is checked keeps the
// monomorphic meta the pre-registration gave it — the earlier use
// fixed a shape the binding may not generalize away from.
func (c *checker) valOf(sym *resolve.Symbol, sp diag.Span) (types.Type, []types.Type) {
	if sym == nil {
		// The resolver's E0201 already reports the name; the
		// recovery meta must not add an E0407 of its own.
		return c.quietMeta(sp, "an unresolved name"), nil
	}
	c.referenced[sym] = true
	if c.hiddenDiag(sym, sp) {
		return c.quietMeta(sp, fmt.Sprintf("the type of `%s`", sym.Name)), nil
	}
	if sym.Kind == resolve.KindBuiltin &&
		(sym.Name == "assert" || sym.Name == "assert_eq" || sym.Name == "snapshot") {
		assertion := sym.Name != "snapshot"
		allowed := c.inTest || (assertion && c.inTestHelper)
		if !allowed {
			// assert/assert_eq compile to rt.Assert*(t, ...) — t is
			// the *testing.T a generated test function binds or a
			// context-needing helper receives from its caller. The
			// restriction is reported here rather than at lowering
			// so a stray reference (a call, a partial application,
			// a value-position name) gets a user diagnostic instead
			// of an internal one; lowering keeps its own guard as
			// the IR contract.
			msg := fmt.Sprintf("`%s` may only be used inside a test block", sym.Name)
			if assertion {
				msg = fmt.Sprintf("`%s` may only be used inside a test block or test helper", sym.Name)
			}
			c.diags.Add(diag.Error("E0803", msg).At(sp).Set("builtin", sym.Name))
		}
	}
	if sig, ok := c.sigOf(sym, sp); ok {
		if _, local := c.vals[sym]; local && sym.Kind == resolve.KindVar {
			return sig.Type, nil
		}
		typ, targs := c.instantiateSig(sig, sp)
		if len(sig.GoConstraints) > 0 {
			c.pendingGens = append(c.pendingGens, &genericUse{sym: sym, sig: sig, targs: targs, sp: sp})
		}
		if c.thunks[sym] || sym.Thunk {
			// A generalized value-let's signature is the niladic
			// thunk `() -> T` (checkLetDecl — or the .gomi member
			// table's Thunk flag, sym.Thunk): the reference denotes
			// the *value*, so it types at the instantiated T — the
			// call is lowering's emission detail (`x[T]()`).
			if inst, ok := types.Chase(typ).(*types.Func); ok {
				return inst.Ret, targs
			}
		}
		return typ, targs
	}
	return c.newMeta(sp, fmt.Sprintf("the type of `%s`", sym.Name)), nil
}

// hiddenDiag reports E0501 for a loaded Go symbol whose signature
// cannot be represented in Gom (spec section 8.5): the resolver
// binds the member so references resolve, and every use site gets
// the reason the loader recorded on the symbol. Returns true when a
// diagnostic was emitted.
func (c *checker) hiddenDiag(sym *resolve.Symbol, sp diag.Span) bool {
	if sym == nil || sym.Hidden == "" {
		return false
	}
	code := diag.Code(sym.HiddenCode)
	if code == "" {
		code = "E0501"
	}
	c.diags.Add(diag.Error(code,
		fmt.Sprintf("Go symbol `%s.%s` is not exposed: %s", sym.Package, sym.Name, sym.Hidden)).
		At(sp).Set("package", sym.Package).Set("symbol", sym.Name).Set("reason", sym.Hidden))
	return true
}

// base is the Base shared by every typed node.
func baseOf(sp diag.Span, t types.Type) Base {
	return Base{Sp: sp, Typ: t}
}

// checkDecls checks each remaining declaration in order, continuing
// past errors — a failed body marks itself with metas, and the loop
// recovers at the next declaration boundary.
func (c *checker) checkDecls(decls []syntax.Decl) {
	// Record every @method before any body is checked — a body
	// earlier in the file may already assign the record to a Go
	// interface the method satisfies.
	for _, d := range decls {
		if fd, ok := d.(*syntax.FnDecl); ok && fd.Method {
			sym := c.declSym(fd.Name, resolve.KindFunc)
			if sig, ok := types.Chase(c.vals[sym]).(*types.Func); ok {
				c.checkMethodDecl(fd, sym, sig)
			}
		}
	}
	for _, d := range decls {
		switch d := d.(type) {
		case *syntax.TypeDecl:
			// Emitted by resolveTypeBodies.
		case *syntax.ImportDecl:
			if imp, ok := c.importOf(d); ok {
				c.imports = append(c.imports, imp)
			}
		case *syntax.FnDecl:
			c.checkFnDecl(d)
		case *syntax.LetDecl:
			c.checkLetDecl(d)
		case *syntax.ExternDecl:
			// Bound by registerValueDecls — there are no bodies.
		case *syntax.TestDecl:
			c.checkTestDecl(d)
		default:
			panic("unreachable")
		}
	}
}

// importRootsByFile returns the canonical package paths of each
// file's Gom imports — the roots a ScopedTypeDeclSource scopes
// its foreign declarations to — grouped by the file the import
// clause lives in (package decls merge across files; imports
// stay file-local). Go imports bind no Gom declarations.
func (c *checker) importRootsByFile(res *resolve.Resolved) map[string][]string {
	roots := map[string][]string{}
	for _, d := range res.File.Decls {
		// Seed every file that contributes a decl so an import-less
		// file still scopes to the ambient (unscoped) decl table —
		// absent keys would drop those candidates entirely.
		roots[d.Span().File] = roots[d.Span().File]
		if id, ok := d.(*syntax.ImportDecl); ok && !id.Go {
			p := res.ImportPathOf(id)
			if p == "" {
				p = id.Path
			}
			if p != "" {
				roots[id.Sp.File] = append(roots[id.Sp.File], p)
			}
		}
	}
	return roots
}

// importOf translates a resolved import into the typed Import node.
// The bound module symbol is kept; the path is the loaded package's
// canonical path (a stdlib short name unfolds — codegen emits that
// path with the clause's bound name as alias).
func (c *checker) importOf(d *syntax.ImportDecl) (Import, bool) {
	path := c.res.ImportPathOf(d)
	if path == "" {
		path = d.Path
	}
	blank := d.Name != nil && d.Name.Name == "_"
	if blank && !d.Go {
		c.diags.Add(diag.Error("E0512",
			"a blank import is Go-only: `import go _ \"path\"`").At(d.Name.Span()))
	}
	return Import{
		Sp:    d.Sp,
		Path:  path,
		IsGo:  d.Go,
		Sym:   c.res.DefOf(d.Name),
		Blank: blank,
	}, true
}

// checkFnDecl checks a function body against its declared signature.
// Parameters carry patterns (a bare name, `()`, or a destructuring
// pattern); each binds against the declared parameter type.
func (c *checker) checkFnDecl(d *syntax.FnDecl) {
	sym := c.declSym(d.Name, resolve.KindFunc)
	sig, ok := types.Chase(c.vals[sym]).(*types.Func)
	if !ok {
		// registerValueDecls always stores a *types.Func for fns.
		sig, c.sigScope[sym] = c.fnSig(d)
		c.vals[sym] = sig
	}
	params := make([]Param, len(d.Params))
	for i, p := range d.Params {
		var pt types.Type
		if i < len(sig.Params) {
			pt = sig.Params[i].Type
		} else {
			// More patterns than the signature provides — only
			// reachable on malformed input; keep a meta.
			pt = c.newMeta(p.Sp, "the parameter type")
		}
		label := ""
		if p.Label != nil {
			label = p.Label.Name
		}
		var pat Pat
		if p.Pat != nil {
			pat = c.checkPat(p.Pat, pt)
		}
		params[i] = Param{Label: label, Pat: pat}
	}
	// The signature's rigid-variable scope stays visible while the
	// body is checked so a nested annotation (`let y : List a`, a
	// lambda parameter, an ascription) resolves `a` to this
	// declaration's own variable.
	prevScope := c.curTScope
	prevTestHelper := c.inTestHelper
	c.curTScope = c.sigScope[sym]
	if sym.TestOnly && sym.Kind == resolve.KindFunc {
		c.inTestHelper = true
	}
	c.bounds = append(c.bounds, boundary{ret: sig.Ret, sp: d.Sp, goDepth: c.goDepth, kind: "fn"})
	var body Expr
	if d.Body != nil {
		if d.Ret != nil {
			body = c.checkExprAt(d.Body, sig.Ret, d.Ret.Span())
		} else {
			body = c.checkExpr(d.Body, sig.Ret)
		}
	}
	c.bounds = c.bounds[:len(c.bounds)-1]
	c.curTScope = prevScope
	c.inTestHelper = prevTestHelper
	fd := &FnDecl{
		Sp:         d.Sp,
		Sym:        sym,
		Sig:        sig,
		Params:     params,
		Body:       body,
		TailRec:    d.TailRec,
		Extern:     d.Extern,
		Method:     d.Method,
		MethodName: d.MethodName,
		// A declared signature's rigid variables are the function's
		// own type parameters — `fn len2 (t: Tree a) -> Int` emits
		// `func len2[A](t Tree[A]) int64`.
		TypeParams: rigidVars(sig),
	}
	c.decls = append(c.decls, fd)
}

// checkLetDecl checks a top-level `let`: the value is checked first
// (so it binds the binding's type), then the pattern is checked
// against it. Bound symbols were pre-registered with metas, so
// references in other declarations already resolve.
//
// Generalization (P2-1, decisions/2026-11-01-value-restriction.md):
// a `let x = v` whose right-hand side is a syntactic value
// generalizes the binding's unsolved metas — the ones not shared
// with the environment — into rigid variables the reference sites
// instantiate per use. Two emission shapes carry that through the
// pipeline (decisions/2026-11-02-let-polymorphism-emission.md):
//
//   - `let f = <lambda>` becomes a function declaration: the
//     symbol's kind flips to KindFunc and the typed decl is a
//     FnDecl with the generalized variables as TypeParams.
//   - `let x = <other syntactic value>` with generalized variables
//     becomes a "thunk": a niladic function declaration
//     `func x[T...]() T` whose references emit `x[T]()`.
//
// A binding stays monomorphic — an ordinary LetDecl — when its
// pattern binds more than a bare variable, when the symbol was
// already consumed by a forward reference (the pre-registered meta
// carries the earlier use's constraints), or when generalization
// found nothing to quantify. A `let` annotation that names type
// variables it cannot bind (the pattern or RHS blocked the flip, or
// the binding is a local let inside a body) is E0412.
func (c *checker) checkLetDecl(d *syntax.LetDecl) {
	if d.Extern {
		c.checkExternLetDecl(d)
		return
	}
	for _, cm := range d.Embed {
		c.diags.Add(diag.Error("E0512",
			"`//gom:embed` applies only to an `@extern let` declaration").At(cm.Sp))
	}
	var want types.Type
	var annScope *tscope
	if d.Type != nil {
		annScope = c.newTScope()
		want = c.typeExpr(d.Type, annScope)
		c.checkScopeTypeParam(d.Type, want, "let annotation")
	} else {
		want = c.newMeta(d.Sp, "the type of the let binding")
	}
	// The environment snapshot generalization subtracts: every
	// value-level symbol bound before this decl, minus the let's own
	// pattern symbols — a meta reachable from another binding is
	// shared and may not be quantified here.
	env := map[*resolve.Symbol]bool{}
	own := map[*resolve.Symbol]bool{}
	for _, s := range c.patSyms(d.Pat) {
		if s != nil {
			own[s] = true
		}
	}
	for s := range c.vals {
		if !own[s] {
			env[s] = true
		}
	}

	// The annotation's variables stay visible inside the right-hand
	// side — `let f : List a -> List a = fn (xs: List a) -> xs`
	// resolves the lambda's `a` to the annotation's own variable.
	prevScope := c.curTScope
	if annScope != nil {
		c.curTScope = annScope
	}
	// A test-only `let f = fn ...` normally flips to a function
	// declaration below, so it can use the same hidden test context
	// as an `@test fn`. If a forward-referenced binding cannot flip
	// and remains a package initializer, analyzeTestContexts rejects
	// the context use there instead.
	testLambdaHelper := false
	if vp, ok := d.Pat.(*syntax.VarPat); ok {
		if _, lambda := d.Value.(*syntax.Lambda); lambda {
			if sym := c.declSym(vp.Name, resolve.KindVar); sym != nil && sym.TestOnly {
				testLambdaHelper = true
			}
		}
	}
	prevTestHelper := c.inTestHelper
	if testLambdaHelper {
		c.inTestHelper = true
	}
	var val Expr
	if d.Value != nil {
		if d.Type != nil {
			val = c.checkExprAt(d.Value, want, d.Type.Span())
		} else {
			val = c.checkExpr(d.Value, want)
		}
	} else {
		// A .gomi-style signature `let name : T` has no body.
		val = &Lit{Base: baseOf(d.Sp, want), Kind: syntax.LitUnit}
	}
	c.curTScope = prevScope
	c.inTestHelper = prevTestHelper
	pat := c.checkPat(d.Pat, want)

	// A let-bound name that is a syntactic value — and was not
	// consumed earlier — may generalize.
	if d.Value != nil {
		if vp, ok := pat.(*VarPat); ok && vp.Sym != nil {
			// conformExpr may have ascribed the introduction's lent
			// labels onto the value — look through it for the
			// lambda.
			if lam, ok := unascribe(val).(*Lambda); ok {
				// `let f = fn ...` — a function binding. The
				// signature keeps the lambda's own shape (its
				// declared arity): nested function-typed bodies
				// stay in Ret position the way fnSig keeps them.
				sig := &types.Func{Ret: lam.Body.Type()}
				sig.Params = make([]types.FuncParam, len(lam.Params))
				for i, p := range lam.Params {
					sig.Params[i] = types.FuncParam{Label: p.Label, Type: p.Pat.Type()}
				}
				// The annotation's labels are the published
				// contract — `let f : ~x: Int -> Int = fn x -> x`
				// calls its lambda positionally but `f ~x: v` at
				// use sites names the parameter introduction lent
				// it.
				sig = lendFuncLabels(sig, want).(*types.Func)
				// A binding already consumed by a forward (or
				// recursive) reference may not generalize: the
				// earlier use recorded a monomorphic shape through
				// the pre-registered meta, and binding it to a
				// rigid variable now would leave the use site
				// holding the meta.
				if !c.referenced[vp.Sym] {
					// Eligible metas bind to fresh rigid
					// variables; rigidVars then reports every
					// quantified variable — generalized metas
					// plus an annotation's own declared
					// variables (`let f : a -> a = ...`) — in
					// the signature's first-occurrence order,
					// the same order instantiation uses at
					// call sites.
					c.generalize(env, sig)
				}
				vars := rigidVars(sig)
				// A referenced binding still flips when its
				// signature stays monomorphic — nothing is left
				// to quantify, so the earlier uses' shape is the
				// declaration's. It must flip: `var f = <func
				// literal>` puts the body inside Go's
				// initialization-dependency analysis, where every
				// (mutually) recursive reference is an
				// initialization cycle; a func declaration has no
				// initializer and escapes it.
				if !c.referenced[vp.Sym] || len(vars) == 0 {
					vp.Sym.Kind = resolve.KindFunc
					c.vals[vp.Sym] = sig
					if c.referenced[vp.Sym] {
						// Uses checked while the symbol was a
						// variable recorded CallUnknown; the
						// callee is statically known now.
						c.reclassifyCalls(vp.Sym, len(sig.Params), val)
					}
					for _, v := range vars {
						c.adoptedAnnVars[v] = true
					}
					c.decls = append(c.decls, &FnDecl{
						Sp: d.Sp, Sym: vp.Sym, Sig: sig,
						Params: lam.Params, Body: lam.Body,
						TypeParams: vars,
					})
					return
				}
			} else if isValue(val) && !c.referenced[vp.Sym] {
				c.generalize(env, want)
				vars := rigidVars(want)
				// The flip is only sound when the value really
				// produced want's type — a failed unify leaves the
				// annotation's variables unbound (E0412 below), and
				// quantifying them would emit a body the residual
				// check rejects. want's labels may be lent — bound in
				// no position of the value's own type — so the pair
				// judges by introduction rules, not stripped shapes.
				if len(vars) > 0 && types.EqualLent(want, val.Type()) {
					// `let x = <value>` — a thunk: a niladic
					// generic function whose body is the value.
					sig := &types.Func{Ret: want}
					vp.Sym.Kind = resolve.KindFunc
					c.vals[vp.Sym] = sig
					c.thunks[vp.Sym] = true
					for _, v := range vars {
						c.adoptedAnnVars[v] = true
					}
					c.decls = append(c.decls, &FnDecl{
						Sp: d.Sp, Sym: vp.Sym, Sig: sig,
						Body: val, TypeParams: vars, Thunk: true,
					})
					return
				}
			}
		}
		// A `let` annotation's variables bind only when the binding
		// generalizes; on a monomorphic let — or on a `let` that
		// could not flip (a destructure pattern, a non-value RHS,
		// an earlier reference) — they are unbound.
		if d.Type != nil {
			before := len(c.diags)
			c.unboundVars(want, d.Type.Span(), annScope)
			if len(c.diags) != before {
				// E0412 already doomed the binding — metas left
				// unsolved inside the value's type are leftovers
				// of the same failure, not separate user errors:
				// `let f : List a = [[]]` needs no third E0407.
				metasIn(val.Type(), func(m *types.Meta) { c.markQuiet(m) })
			}
		}
		if d.Type == nil {
			c.monomorphicLets = append(c.monomorphicLets, pat)
		}
	}
	c.decls = append(c.decls, &LetDecl{
		Sp:    d.Sp,
		Pat:   pat,
		Value: val,
	})
}

// checkExternLetDecl checks `@extern let name : T` — a package
// variable supplied by hand-written Go, or generated from a
// `//gom:embed` directive (spec section 8.10). The annotation is
// required (the parser reports a missing one; tolerance covers
// hand-built trees). With //gom:embed the type must be one
// `//go:embed` admits: String, `Go.Slice Byte`, or a named Go type
// (embed.FS and friends). The patterns themselves validate at Go
// build time — a missing file is `go build`'s error, not Gom's.
func (c *checker) checkExternLetDecl(d *syntax.LetDecl) {
	var want types.Type
	if d.Type != nil {
		want = c.typeExpr(d.Type, c.newTScope())
	} else {
		want = c.newMeta(d.Sp, "the type of the extern let binding")
	}
	pat := c.checkPat(d.Pat, want)
	var patterns []string
	for _, cm := range d.Embed {
		pats, ok := splitEmbedPatterns(strings.TrimPrefix(cm.Text, "gom:embed"))
		if !ok {
			c.diags.Add(diag.Error("E0512",
				"malformed `//gom:embed` pattern list").At(cm.Sp))
			continue
		}
		if len(pats) == 0 {
			c.diags.Add(diag.Error("E0512",
				"`//gom:embed` needs at least one file pattern").At(cm.Sp))
			continue
		}
		patterns = append(patterns, pats...)
	}
	if len(patterns) > 0 && !embedAdmissible(want) {
		c.diags.Add(diag.Error("E0512",
			fmt.Sprintf("a `//gom:embed` variable must be String, `Go.Slice Byte` or a named Go type, found %s", want)).At(d.Sp))
	}
	c.decls = append(c.decls, &LetDecl{
		Sp: d.Sp, Pat: pat, Extern: true, Embed: patterns,
	})
}

// splitEmbedPatterns splits a //gom:embed directive's pattern list on
// whitespace. Go's //go:embed accepts double-quoted and backquoted
// patterns for filenames containing spaces — the quotes stay on the
// pattern so codegen can emit them verbatim. ok is false on an
// unbalanced quote, a pattern glued to the directive name
// (`//gom:embed"x"`), or adjacent patterns with no whitespace
// between them (`"a" "b"` is fine, `"a""b"` is not).
func splitEmbedPatterns(rest string) (pats []string, ok bool) {
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return nil, false
	}
	for {
		rest = strings.TrimLeft(rest, " \t\r")
		if rest == "" {
			return pats, true
		}
		if q := rest[0]; q == '"' || q == '`' {
			j := 1
			for j < len(rest) && rest[j] != q {
				if q == '"' && rest[j] == '\\' {
					j++
				}
				j++
			}
			if j >= len(rest) {
				return nil, false
			}
			pats = append(pats, rest[:j+1])
			rest = rest[j+1:]
			if rest != "" && rest[0] != ' ' && rest[0] != '\t' && rest[0] != '\r' {
				return nil, false
			}
			continue
		}
		if i := strings.IndexAny(rest, " \t\r"); i >= 0 {
			pats = append(pats, rest[:i])
			rest = rest[i:]
		} else {
			return append(pats, rest), true
		}
	}
}

// embedAdmissible reports whether t is a type `//go:embed` accepts:
// string, []byte, or a named Go type such as embed.FS.
func embedAdmissible(t types.Type) bool {
	switch t := types.Chase(t).(type) {
	case *types.Con:
		if t.Name == "String" && t.Qual == "" {
			return true
		}
		if t.Qual == "Go" && t.Name == "Slice" && len(t.Args) == 1 {
			if el, ok := types.Chase(t.Args[0]).(*types.Con); ok && el.Name == "Byte" {
				return true
			}
		}
	case *types.Go:
		return true
	case *types.Func, *types.Meta, *types.Tuple, *types.Var:
	default:
		panic("unreachable")
	}
	return false
}

// checkTopLevelLetScopes prevents rigid variables from escaping their
// declaring function through unification with a top-level let. Run after
// finalization: a later use may have solved the binding's original meta.
// Generalized lets returned FnDecls and do not enter this list; annotated
// lets already report their own unbound variables at the annotation.
func (c *checker) checkTopLevelLetScopes() {
	for _, pat := range c.monomorphicLets {
		for _, v := range rigidVars(pat.Type()) {
			if c.reportedUnbound[v] {
				continue
			}
			c.reportedUnbound[v] = true
			c.diags.Add(diag.Error("E0412",
				fmt.Sprintf("unbound type variable `%s`", v)).
				At(pat.Span()).Set("var", v.String()))
		}
	}
}

// lambdaAnnScope is a lambda's own rigid-variable scope plus the
// span its unbound variables report at.
type lambdaAnnScope struct {
	sc *tscope
	sp diag.Span
}

// checkLambdaAnnScopes reports E0412 for rigid variables a lambda
// parameter annotation minted that nothing binds: variables the
// enclosing signature owns resolve through the scope chain (never
// owned by the lambda scope), and variables a top-level let's
// generalization adopted into the binding's TypeParams are bound —
// anything left would emit an undeclared Go type parameter.
func (c *checker) checkLambdaAnnScopes() {
	for _, e := range c.lambdaAnnScopes {
		for v := range e.sc.owned {
			if c.adoptedAnnVars[v] || c.reportedUnbound[v] {
				continue
			}
			c.reportedUnbound[v] = true
			c.diags.Add(diag.Error("E0412",
				fmt.Sprintf("unbound type variable `%s`", v)).
				At(e.sp).Set("var", v.String()))
		}
	}
}

// unboundVars reports E0412 for every rigid variable of t the
// annotation's own scope minted — a type variable with no quantifier
// to bind it. Variables resolved through an enclosing signature's
// scope (`let y : List a` inside `fn f (xs: List a)`) are bound by
// that declaration and skipped; metas are not the annotation's own.
func (c *checker) unboundVars(t types.Type, sp diag.Span, sc *tscope) {
	for _, v := range rigidVars(t) {
		if !sc.owned[v] {
			continue
		}
		c.diags.Add(diag.Error("E0412",
			fmt.Sprintf("unbound type variable `%s`", v)).
			At(sp).Set("var", v.String()))
	}
}

// generalize binds the unification variables of t that belong to this
// binding alone — occurring in t, not reachable from the environment's
// types, and free of constraint flags — to fresh rigid variables, and
// returns them in first-occurrence order. env is the set of
// value-level symbols bound before the binding's own pattern. A meta
// carrying a constraint (numeric, ordered, equality, integral,
// float, or the quiet/silent recovery flags) is left for defaulting
// or E0407: `1` generalizes to nothing because its literal meta is
// Int-bound by default, and a quiet meta belongs to a diagnostic
// already reported.
func (c *checker) generalize(env map[*resolve.Symbol]bool, t types.Type) []*types.Var {
	shared := map[*types.Meta]bool{}
	markShared := func(m *types.Meta) { shared[m] = true }
	for s := range env {
		metasIn(c.vals[s], markShared)
	}
	// Metas pinned by an open deferred obligation — a member
	// selection's receiver and standing type, a deferred
	// application's result and provisionally checked arguments —
	// belong to the obligation, not to this binding. Quantifying
	// one would bind it to a rigid variable, which neither the
	// member lookup (a type variable owns no field set) nor the
	// replay's unify (a Var cannot become time.Time) can use: the
	// binding stays monomorphic so a later use binds the receiver
	// concretely and revisitSelects resolves the member.
	for _, me := range c.pendingSels {
		metasIn(me.Recv.Type(), markShared)
		metasIn(me.Type(), markShared)
	}
	for _, pa := range c.pendingApplies {
		metasIn(pa.ap.Type(), markShared)
		for _, a := range pa.ap.Args {
			if a.Value != nil {
				metasIn(a.Value.Type(), markShared)
			}
		}
	}
	used := map[string]bool{}
	for _, v := range rigidVars(t) {
		used[v.Name] = true
	}
	var vars []*types.Var
	metasIn(t, func(m *types.Meta) {
		if shared[m] {
			return
		}
		if r := c.metas[m]; r != nil &&
			(r.num || r.ord || r.eq || r.flo || r.intg || r.quiet || r.silent) {
			return
		}
		v := &types.Var{ID: c.nextVar, Name: genName(used)}
		c.nextVar++
		m.Bind(v)
		vars = append(vars, v)
	})
	return vars
}

// genName picks the next unused variable name `a`, `b`, ..., `z`,
// `a1`, `b1`, ... — used records the names rigidVars already found.
func genName(used map[string]bool) string {
	for suffix := 0; ; suffix++ {
		for r := 'a'; r <= 'z'; r++ {
			name := string(r)
			if suffix > 0 {
				name = fmt.Sprintf("%s%d", name, suffix)
			}
			if !used[name] {
				used[name] = true
				return name
			}
		}
	}
}

// metasIn walks t chasing bound metas and calls fn on each unbound
// meta in first-occurrence order, deduplicated by identity.
func metasIn(t types.Type, fn func(*types.Meta)) {
	seen := map[*types.Meta]bool{}
	var walk func(t types.Type)
	walk = func(t types.Type) {
		switch t := types.Chase(t).(type) {
		case *types.Meta:
			if !seen[t] {
				seen[t] = true
				fn(t)
			}
		case *types.Var:
		case *types.Con:
			for _, a := range t.Args {
				walk(a)
			}
		case *types.Func:
			for _, p := range t.Params {
				walk(p.Type)
			}
			walk(t.Ret)
		case *types.Tuple:
			for _, e := range t.Elems {
				walk(e)
			}
		case *types.Go:
			for _, a := range t.Args {
				walk(a)
			}
		default:
			panic("unreachable")
		}
	}
	walk(t)
}

// hasUnsolvedMeta reports whether t's chased form still contains an
// unbound meta anywhere — the deferral test for member selections
// and field writes whose receiver's shape is known but not yet
// concrete (`Ptr ?m` waits for the use site to pin `?m`).
func hasUnsolvedMeta(t types.Type) bool {
	found := false
	metasIn(t, func(*types.Meta) { found = true })
	return found
}

// isValue reports whether x is a syntactic value per the value
// restriction (decisions/2026-11-01-value-restriction.md): a literal,
// a lambda, a constructor applied to values or referenced bare as a
// constant, or a tuple/list/record composed of values. Applications
// of ordinary functions, and every other expression, are not values —
// `let r = Ref.new []` stays monomorphic and reports E0407 on its
// unsolved element meta.
func isValue(x Expr) bool {
	switch x := x.(type) {
	case *Lit:
		return true
	case *Lambda:
		return true
	case *Var:
		// A bare constructor constant (None) is a value; a function
		// reference is not a *saturated* value form — but the spec's
		// "constructor applications" read includes the nullary one.
		return x.Sym != nil && x.Sym.Kind == resolve.KindCtor &&
			!isFuncT(x.Type())
	case *MemberExpr:
		return x.Sym != nil && x.Sym.Kind == resolve.KindCtor &&
			!isFuncT(x.Type())
	case *TupleLit:
		for _, e := range x.Elems {
			if !isValue(e) {
				return false
			}
		}
		return true
	case *ListLit:
		// A `..rest` element is a *Spread — not a value — so a
		// spread list is excluded by the element check itself.
		for _, e := range x.Elems {
			if !isValue(e) {
				return false
			}
		}
		return true
	case *RecordLit:
		if x.With != nil {
			return false
		}
		for _, f := range x.Fields {
			if !isValue(f.Value) {
				return false
			}
		}
		return true
	case *Apply:
		// A saturated constructor application whose arguments are
		// all values (`Some (1, 2)`, `Ok v`) is a value.
		if x.Call.Callee == nil || x.Call.Callee.Kind != resolve.KindCtor ||
			x.Call.Applied != x.Call.Arity {
			return false
		}
		for _, a := range x.Args {
			if !isValue(a.Value) {
				return false
			}
		}
		return true
	case *Ascribe:
		// A `Go.conv` Ascribe computes a conversion — not a
		// syntactic value. A plain Ascribe carries only its type
		// annotation, so the restriction sees through it, and a
		// literal materialization (Mat) shares the scalar's
		// representation — `let tag : Tag a = "x"` binds a value.
		return (!x.Conv || x.Mat) && isValue(x.X)
	case *Hole, *Unary, *Binary, *StrInterp, *If, *Match, *Block,
		*Let, *Ignore, *Try, *FieldAssign, *GoExpr, *For,
		*SelectExpr, *Spread:
		return false
	default:
		panic("unreachable")
	}
}

// unascribe peels non-conversion *Ascribe layers — a conform-time
// type annotation — so shape matches see the expression
// underneath. A `Go.conv` Ascribe is a real computation, not an
// annotation: the wrapped value is not what flows.
func unascribe(e Expr) Expr {
	for {
		if as, ok := e.(*Ascribe); ok && !as.Conv {
			e = as.X
			continue
		}
		return e
	}
}

// isFuncT reports whether t is a function type — used to tell a
// nullary constructor constant (a value) from a curried constructor
// reference (not a *saturated* value).
func isFuncT(t types.Type) bool {
	_, ok := types.Chase(t).(*types.Func)
	return ok
}

// targsOf returns the instantiation arguments a callee-position
// expression recorded — the Var/MemberExpr TypeArgs that CallInfo
// mirrors for direct calls.
func targsOf(e Expr) []types.Type {
	switch e := e.(type) {
	case *Var:
		return e.TypeArgs
	case *MemberExpr:
		return e.TypeArgs
	case *Lit, *Apply, *Hole, *Unary, *Binary, *StrInterp, *Lambda,
		*If, *Match, *Block, *Let, *Ignore, *Try, *FieldAssign,
		*GoExpr, *For, *SelectExpr, *ListLit, *Spread, *TupleLit,
		*RecordLit, *Ascribe:
		return nil
	default:
		panic("unreachable")
	}
}

// ctorADTArgs returns the instantiated type arguments a constructor
// reference carries — the Con.Args of its result type. That is the
// order generated code instantiates the variant's ADT in:
// `result.Err` is declared `func Err[A, E](v E) Result[A, E]`, so the
// emitted `result.Err[A, E]` wants the result's [a, e], not the
// signature's occurrence order (`e -> Result a e`, which collects
// e first).
func ctorADTArgs(t types.Type) []types.Type {
	_, ret := flattenFunc(t)
	if c, ok := types.Chase(ret).(*types.Con); ok {
		return c.Args
	}
	return nil
}

// bindExternDecl records an extern block's entries as value
// bindings: each `fn` signature is the Gom-facing view of the Go
// member it overrides. The SignatureSource — when it implements
// ExternSource — is asked to bind the entry: it validates the
// declaration against the raw Go signature (reporting E0509 at the
// entry when it does not admit the override) and installs the Go-side
// call facts lowering needs.
func (c *checker) bindExternDecl(d *syntax.ExternDecl) {
	for _, e := range d.Entries {
		switch e := e.(type) {
		case *syntax.ExternFn:
			sc := c.newTScope()
			params := make([]types.FuncParam, len(e.Params))
			for i, p := range e.Params {
				fp := types.FuncParam{}
				if p.Label != nil {
					fp.Label = p.Label.Name
				}
				switch {
				case p.Type != nil:
					fp.Type = c.typeExpr(p.Type, sc)
					c.checkScopeTypeFree(p.Type, fp.Type, fmt.Sprintf("extern parameter of `%s`", e.Name.Name))
				case isUnitLitPat(p.Pat):
					// `fn F ()` — the zero-argument Go function
					// spelling: the `()` pattern binds a Unit
					// value, so the param's type is Unit (not a
					// meta that would report E0407 later).
					fp.Type = types.Unit
				default:
					fp.Type = c.newMeta(p.Sp, fmt.Sprintf("the parameter of extern `%s`", e.Name.Name))
				}
				params[i] = fp
			}
			var ret types.Type
			if e.Ret != nil {
				ret = c.typeExpr(e.Ret, sc)
				c.checkScopeTypeFree(e.Ret, ret, fmt.Sprintf("extern return type of `%s`", e.Name.Name))
			} else {
				ret = types.Unit
			}
			// e.Name is never nil — the parser inserts a recovery
			// `_` ident when the entry's name is missing.
			sym := c.declSym(e.Name, resolve.KindFunc)
			sym.IsGo = true
			// Unflattened: the extern entry's parameter list is the
			// Go callee's declared arity.
			sig := &types.Func{Params: params, Ret: ret}
			// An extern signature's unqualified builtin spellings
			// resolve to the file's own `type` decls when they
			// shadow — a shape the bound Go callee does not
			// produce; reject the entry (E0415), one complaint per
			// shadowed name the signature spells.
			for _, name := range c.shadowedNamesInType(sig) {
				c.shadowedErr(e.Sp, fmt.Sprintf("the signature of extern `%s`", e.Name.Name), name)
			}
			c.vals[sym] = sig
			c.bindExtern(sym, e, sig)
		default:
			panic("unreachable")
		}
	}
}

// isUnitLitPat reports whether pat is the `()` literal pattern —
// how the zero-argument parameter of an extern `fn` is spelled.
func isUnitLitPat(pat syntax.Pat) bool {
	lp, ok := pat.(*syntax.LitPat)
	return ok && lp.Lit != nil && lp.Lit.Kind == syntax.LitUnit
}

// bindExtern asks the SignatureSource to bind one `extern fn` to its
// Go member. Issues come back as E0509 diagnostics at the entry;
// a clean bind records the override signature in externBound, which
// sigOf prefers over the plain declared one (it knows the raw Go
// signature's variadicness). Sources without ExternSource support
// leave the declared signature standing on its own.
func (c *checker) bindExtern(sym *resolve.Symbol, e *syntax.ExternFn, sig *types.Func) {
	if c.src == nil {
		return
	}
	es, ok := c.src.(ExternSource)
	if !ok {
		return
	}
	bound, issues := es.BindExtern(sym, Signature{Type: sig})
	for _, issue := range issues {
		d := diag.Error("E0509", issue.Message).
			At(e.Sp).
			Set("extern", e.Name.Name).
			Set("member", sym.Package+"."+sym.Name)
		for k, v := range issue.Data {
			d = d.Set(k, v)
		}
		c.diags.Add(d)
	}
	if len(issues) == 0 && bound.Type != nil {
		c.externBound[sym] = bound
	}
}

// checkTestDecl checks a `test` block: the body's type must be Unit
// or `Result Unit e` (spec section 11.1). The test block is a `try`
// escape boundary — `try` inside a test escapes to the test.
func (c *checker) checkTestDecl(d *syntax.TestDecl) {
	ret := c.newMeta(d.Sp, "the test body's result type")
	c.bounds = append(c.bounds, boundary{ret: ret, sp: d.Sp, goDepth: c.goDepth, kind: "test"})
	c.inTest = true
	body := c.checkExpr(d.Body, nil)
	c.inTest = false
	c.bounds = c.bounds[:len(c.bounds)-1]
	// The boundary ret records what a `try` inside demanded: Result
	// a e. Unify it with the body's own type (lifted into Result
	// when a try fixed it) so its metas do not stay dangling.
	if bt := types.Chase(ret); c.isBuiltinCon(bt, "Result") {
		var lifted types.Type
		var errT types.Type
		if c.isBuiltinCon(types.Chase(body.Type()), "Result") {
			lifted = body.Type()
		} else {
			errT = c.newMeta(body.Span(), "the test's error type")
			lifted = types.Result(body.Type(), errT)
		}
		if !c.unify(ret, lifted, body.Span()) {
			c.markQuiet(ret)
			// The lifted error meta never saw a constraint — the
			// boundary mismatch is the whole story.
			c.markQuiet(errT)
		}
	} else {
		if !c.unify(ret, body.Type(), body.Span()) {
			c.markQuiet(ret)
		}
	}
	switch t := types.Chase(body.Type()).(type) {
	case *types.Con:
		if c.isBuiltinCon(t, "Unit") {
			break
		}
		if c.isBuiltinCon(t, "Result") && len(t.Args) == 2 &&
			c.isBuiltinCon(types.Chase(t.Args[0]), "Unit") {
			// A test's error channel is free: nothing else pins it,
			// so a still-open error meta defaults to GoError rather
			// than surfacing as an unsolved variable.
			if m, ok := types.Chase(t.Args[1]).(*types.Meta); ok {
				c.bind(m, types.GoError, body.Span())
			}
			break
		}
		c.testBodyError(body.Span(), body.Type())
	case *types.Meta:
		// An unconstrained unknown may still be Unit; a constrained
		// one can never be Unit-or-Result — that is E0801's shape.
		if r := c.recOf(t); r != nil && (r.num || r.flo || r.intg || r.ord) {
			c.testBodyError(body.Span(), body.Type())
		} else {
			c.bind(t, types.Unit, body.Span())
		}
	case *types.Var, *types.Func, *types.Tuple, *types.Go:
		c.testBodyError(body.Span(), body.Type())
	default:
		panic("unreachable")
	}
	c.decls = append(c.decls, &TestDecl{
		Sp:     d.Sp,
		Name:   d.Name,
		NameSp: d.NameSp,
		Body:   body,
	})
}

// testBodyError reports E0801 for a test block of a disallowed type.
// When the body spells a file-local `type Unit`/`type Result` the
// rule's complaint is the shadowing instead (E0415) — "got Result"
// would read as a tautology for the declaration the file wrote.
func (c *checker) testBodyError(sp diag.Span, t types.Type) {
	if con, ok := types.Chase(t).(*types.Con); ok && con.Qual == "" &&
		(con.Name == "Unit" || con.Name == "Result") && c.shadowedBuiltin(con.Name) {
		c.shadowedErr(sp, "a test body (it must produce the builtin Unit or `Result Unit e`)", con.Name)
		return
	}
	td := types.Display(t, metaNamer())
	c.diags.Add(diag.Error("E0801",
		fmt.Sprintf("a test body must have type Unit or Result Unit e, got %s", td)).
		At(sp).Set("type", td))
}

// isCon reports whether t is the nullary builtin constructor name.
func isCon(t types.Type, name string) bool {
	con, ok := t.(*types.Con)
	return ok && con.Qual == "" && con.Name == name
}

// --- builtin-name shadowing (E0415) ---
//
// A file-local `type` declaration may reuse a builtin name — `type
// Result`, `type Option`, `type Int` — and then shadows the builtin
// *completely*: an unqualified `Con{Name: n}` anywhere in the file's
// own types denotes the local declaration, not the builtin (the
// resolver binds the name to the file's symbol; both spellings are
// the same Con). Constructs that specifically need the builtin —
// `try`/`|?>`, the builtin constructors, list literals, select
// binds, comparison results, literals, and signatures supplied from
// outside the file — report E0415 instead of silently treating the
// local type as the builtin's representation.
//
// shadowedBuiltin tells the two spellings apart by declaration: the
// builtins registerBuiltinTypes enters into tyCons carry no symbol
// (Option, Result), while every file declaration registers its
// resolved symbol. The remaining builtin names live only in
// builtinTypeArity, so an absent entry means "no declaration".

// shadowedBuiltin reports whether the file declares a `type` under
// the unqualified builtin name, making the builtin unreachable. A
// name that is not a builtin at all — `type Shape` — never counts,
// however it resolves.
func (c *checker) shadowedBuiltin(name string) bool {
	if _, ok := builtinTypeArity[name]; !ok {
		return false
	}
	ti, ok := c.tyCons[conKey{qual: "", name: name}]
	return ok && ti.sym != nil
}

// isBuiltinCon reports whether t is the *builtin* constructor name —
// an unqualified Con the file's declarations do not shadow. Sites
// that consume a builtin-shaped value (the escape machinery, test
// bodies, method receivers) must distinguish `type Result`'s local
// Con from the stdlib one the name usually spells.
func (c *checker) isBuiltinCon(t types.Type, name string) bool {
	return isCon(t, name) && !c.shadowedBuiltin(name)
}

// shadowedErr reports E0415 — a construct needs a builtin type the
// package's own declaration shadows into unreachability.
func (c *checker) shadowedErr(sp diag.Span, what, name string) {
	c.diags.Add(diag.Error("E0415",
		fmt.Sprintf("%s needs the builtin `%s`, but the package declares a `type %s` shadowing it", what, name, name)).
		At(sp).Set("builtin", name).Set("construct", what))
}

// boolResult types a node that produces the builtin Bool — under a
// file-local `type Bool` the produced `==`/comparison value cannot be
// the declared type, so the construct is E0415.
func (c *checker) boolResult(sp diag.Span, what string) types.Type {
	if c.shadowedBuiltin("Bool") {
		c.shadowedErr(sp, what, "Bool")
	}
	return types.Bool
}

// unitResult types a node that produces the builtin Unit — under a
// file-local `type Unit` the produced `()` cannot be the declared
// type, so the construct is E0415.
func (c *checker) unitResult(sp diag.Span, what string) types.Type {
	if c.shadowedBuiltin("Unit") {
		c.shadowedErr(sp, what, "Unit")
	}
	return types.Unit
}

// shadowKey deduplicates E0415s a signature lookup reports — one
// (symbol, shadowed-builtin) complaint is emitted once per file, no
// matter how many use sites consult the signature. The complaint is
// about the callee's own unrepresentable signature, not the call
// site, so repeating it per span only adds noise.
type shadowKey struct {
	sym  *resolve.Symbol
	name string
}

// shadowedSigDiag reports E0415 when a foreign or builtin signature
// mentions a builtin the file shadows. Sources outside the file — a
// Go import's signature, a loaded .gomi member's, the builtin
// table's — spell builtins unqualified; under a local `type Result`
// such a `Result` resolves to the file's own declaration, a type the
// foreign callee neither takes nor returns.
func (c *checker) shadowedSigDiag(sym *resolve.Symbol, sp diag.Span, t types.Type) {
	if c.seenShadow == nil {
		c.seenShadow = map[shadowKey]bool{}
	}
	for _, name := range c.shadowedNamesInType(t) {
		k := shadowKey{sym: sym, name: name}
		if c.seenShadow[k] {
			continue
		}
		c.seenShadow[k] = true
		c.shadowedErr(sp, fmt.Sprintf("the signature of `%s`", sym.Name), name)
	}
}

// shadowedNamesInType returns every unqualified Con name in t the
// file shadows, in first-occurrence order with duplicates removed —
// a signature spelling two shadowed builtins earns one E0415 each,
// not just the first name found.
func (c *checker) shadowedNamesInType(t types.Type) []string {
	var out []string
	seen := map[string]bool{}
	var walk func(t types.Type)
	walk = func(t types.Type) {
		switch t := types.Chase(t).(type) {
		case *types.Var, *types.Meta:
		case *types.Con:
			if t.Qual == "" && c.shadowedBuiltin(t.Name) && !seen[t.Name] {
				seen[t.Name] = true
				out = append(out, t.Name)
			}
			for _, a := range t.Args {
				walk(a)
			}
		case *types.Func:
			ps, ret := flattenFunc(t)
			for _, p := range ps {
				walk(p.Type)
			}
			walk(ret)
		case *types.Tuple:
			for _, e := range t.Elems {
				walk(e)
			}
		case *types.Go:
			for _, a := range t.Args {
				walk(a)
			}
		default:
			panic("unreachable")
		}
	}
	walk(t)
	return out
}

// isShadowedCon reports whether t spells the file-local declaration
// of the builtin name — the case a builtin-shape consumer must
// reject rather than silently read as the builtin.
func (c *checker) isShadowedCon(t types.Type, name string) bool {
	con, ok := types.Chase(t).(*types.Con)
	return ok && con.Qual == "" && con.Name == name && c.shadowedBuiltin(name)
}
func (c *checker) registerValueDecls(decls []syntax.Decl) {
	for _, d := range decls {
		switch d := d.(type) {
		case *syntax.FnDecl:
			sym := c.declSym(d.Name, resolve.KindFunc)
			sig, sc := c.fnSig(d)
			c.vals[sym] = sig
			c.sigScope[sym] = sc
		case *syntax.LetDecl:
			for _, sym := range c.patSyms(d.Pat) {
				if sym != nil {
					c.vals[sym] = c.newMeta(d.Sp, fmt.Sprintf("the type of `%s`", sym.Name))
				}
			}
		case *syntax.ExternDecl:
			// Extern entries are value bindings like fn decls —
			// their signatures must be in place before the bodies
			// that call them check (the resolver already merged
			// them into the package's member table).
			c.bindExternDecl(d)
		case *syntax.TypeDecl, *syntax.ImportDecl,
			*syntax.TestDecl:
			// No value bindings to pre-register.
		default:
			panic("unreachable")
		}
	}
}

// fnSig resolves a function declaration's signature `p1 ... -> R`
// into its *declared* shape: Params is exactly the written parameter
// list and Ret the written return type — which may itself be a
// *types.Func when the function returns a function. Callers flatten
// the type for curried application and use len(Params) as the
// declared arity (CallInfo.Arity). Unannotated parameters get metas
// (the grammar requires annotations; tolerance keeps hand-built
// inputs checkable). A `()` parameter is a Unit parameter.
func (c *checker) fnSig(d *syntax.FnDecl) (*types.Func, *tscope) {
	sc := c.newTScope()
	params := make([]types.FuncParam, len(d.Params))
	for i, p := range d.Params {
		fp := types.FuncParam{}
		if p.Label != nil {
			fp.Label = p.Label.Name
		}
		if p.Type != nil {
			fp.Type = c.typeExpr(p.Type, sc)
			c.checkScopeTypeParam(p.Type, fp.Type, fmt.Sprintf("parameter of `%s`", d.Name.Name))
		} else if lp, ok := p.Pat.(*syntax.LitPat); ok && lp.Lit.Kind == syntax.LitUnit {
			// The `()` parameter — the function takes Unit.
			fp.Type = types.Unit
		} else {
			fp.Type = c.newMeta(p.Sp, fmt.Sprintf("the parameter of `%s`", d.Name.Name))
		}
		params[i] = fp
	}
	var ret types.Type
	if d.Ret != nil {
		ret = c.typeExpr(d.Ret, sc)
		c.checkScopeTypeResult(d.Ret, ret, fmt.Sprintf("return type of `%s`", d.Name.Name))
	} else {
		ret = c.newMeta(d.Sp, fmt.Sprintf("the return type of `%s`", d.Name.Name))
	}
	// Not types.Fn: Fn would flatten a function-typed Ret into the
	// parameter list, losing the declared arity — `fn mk () -> (Int
	// -> Int)` declares one parameter, and `mk ()` is CallDirect
	// rather than CallPartial.
	return &types.Func{Params: params, Ret: ret}, sc
}

// patSyms collects the symbols a surface pattern binds (VarPat and
// AsPat names) — used to pre-register top-level let bindings.
func (c *checker) patSyms(p syntax.Pat) []*resolve.Symbol {
	var out []*resolve.Symbol
	var walk func(p syntax.Pat)
	walk = func(p syntax.Pat) {
		switch p := p.(type) {
		case *syntax.WildPat:
		case *syntax.VarPat:
			out = append(out, c.declSym(p.Name, resolve.KindVar))
		case *syntax.TypePat:
			if p.Name != nil {
				out = append(out, c.declSym(p.Name, resolve.KindVar))
			}
		case *syntax.LitPat:
		case *syntax.CtorPat:
			for _, a := range p.Args {
				walk(a.Pat)
			}
			for _, f := range p.Fields {
				if f.Punned() {
					out = append(out, c.declSym(f.Name, resolve.KindVar))
				} else {
					walk(f.Pat)
				}
			}
		case *syntax.TuplePat:
			for _, e := range p.Elems {
				walk(e)
			}
		case *syntax.RecordPat:
			for _, f := range p.Fields {
				if f.Punned() {
					out = append(out, c.declSym(f.Name, resolve.KindVar))
				} else {
					walk(f.Pat)
				}
			}
		case *syntax.ListPat:
			for _, e := range p.Elems {
				walk(e)
			}
			if p.Rest != nil {
				walk(p.Rest)
			}
		case *syntax.OrPat:
			// Every alternative binds the same names; the first
			// gives the symbols for pre-registration.
			if len(p.Alts) > 0 {
				walk(p.Alts[0])
			}
		case *syntax.AsPat:
			walk(p.Pat)
			out = append(out, c.declSym(p.Name, resolve.KindVar))
		default:
			panic("unreachable")
		}
	}
	if p != nil {
		walk(p)
	}
	return out
}

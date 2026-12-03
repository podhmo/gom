package core

import (
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/types"
)

// Decl is a top-level declaration in a Core IR file. The interface
// is sealed: every variant is declared in this package and type
// switches over Decl must end with `default: panic("unreachable")`.
// Imports live on File, not as decls.
//
//sumtype:decl
type Decl interface {
	Span() diag.Span
	isDecl()
}

// FuncDecl is a top-level function definition — emitted at its
// declared arity as `func f(A1, ..., Am) R'` where R' may itself be
// a flattened func type (P0-2).
type FuncDecl struct {
	Sp  diag.Span
	Sym *resolve.Symbol // KindFunc, or KindVar for ValueAlias; TestOnly marks @test definitions
	// ValueAlias marks a static function-valued let emitted as a named
	// arity-one wrapper. Sym keeps KindVar and references remain Var /
	// CallFunc, preserving the canonical function-value convention.
	ValueAlias bool
	// IsEntry marks the program entry — `fn main () -> Unit` in
	// `package main` — decided by lowering (docs/design.md section
	// 2.1: codegen consumes the flag, it does not re-derive the rule
	// from the package and symbol names). Codegen emits it as
	// `func main()`: no parameters, no result.
	IsEntry bool
	// Exported marks a member of the package's public surface —
	// a `fn`/`let` the package's .gomi names (spec section 5).
	// Lowering decides it from Env.Exported; codegen emits the
	// capitalized identifier (`fn area` → `Area`) instead of the
	// unexported camelCase it gives private declarations.
	Exported bool
	// TailRec records the `@tailrec` requirement attribute — the
	// declaration opts into the R1–R4 audit (lower/tailrec.go).
	// R1–R3 run in the per-file pass; R4's reference-cycle check
	// is a unit property and runs in lower.CheckTailRecMutual.
	// Codegen does not read it: the TailCall → loop conversion is
	// unconditional.
	TailRec bool
	// TypeParams are the declared type parameters in source order —
	// the order the type's instantiation arguments are given in.
	// Nil while the definition is monomorphic.
	TypeParams []*types.Var
	// Extern marks an `@extern fn` signature: the node exists so
	// indexDecls claims the package-scope name and sibling
	// references emit it consistently. Fn carries the canonical
	// signature and declared parameter slots but no Body — the
	// implementation is hand-written Go in the same package, and
	// codegen emits a backing type witness rather than a function
	// body.
	Extern bool
	// Method marks an `@method fn` (decisions/2026-11-21-go-iface-impl):
	// Fn.Params[0] is the receiver and codegen additionally emits a
	// forwarding Go method on the receiver's record type.
	Method bool
	// MethodName is the verbatim Go method name from
	// `@method(GoName)` — empty derives it via ExportName(Sym.Name).
	MethodName string
	Fn         *Func
}

func (*FuncDecl) isDecl()           {}
func (n *FuncDecl) Span() diag.Span { return n.Sp }

// VarDecl is a top-level `let` — a package-level value. Its body is
// a Body because the initializer may need statements; codegen emits
// `var name T = func() T { ... }()` when the initializer is not a
// single expression.
type VarDecl struct {
	Sp  diag.Span
	Sym *resolve.Symbol // KindVar
	// Exported marks a member of the package's public surface —
	// see FuncDecl.Exported.
	Exported bool
	// DiagName is the name diagnostics print for this variable
	// instead of Sym.Name — set when lowering mints a hidden
	// temporary for a top-level `let` pattern (`let (a, _)`), so a
	// message never names a generated `tmpN`. Empty for ordinary
	// bindings, which print Sym.Name. Codegen does not read it.
	DiagName string
	Body     *Body
	// Extern marks an `@extern let`: the Go package variable is
	// supplied by hand-written Go — codegen emits nothing — unless
	// Embed is non-empty, in which case codegen emits
	// `//go:embed <patterns>` + `var name <Typ>` (spec section 8.10).
	Extern bool
	// Embed carries the `//gom:embed` file patterns in directive
	// order; nil unless Extern is set.
	Embed []string
	// Typ is the declared type — set only when Extern, since a
	// body-less decl has no Body.Tail.Type() to read.
	Typ types.Type
}

func (*VarDecl) isDecl()           {}
func (n *VarDecl) Span() diag.Span { return n.Sp }

// TestDecl is a `test "name" { ... }` block, split out at lowering so
// codegen can route it to _test.go (docs/design.md section 4.8). The
// block is a Func — a function boundary for escapes, with no params.
type TestDecl struct {
	Sp     diag.Span
	Name   string
	NameSp diag.Span
	Fn     *Func
}

func (*TestDecl) isDecl()           {}
func (n *TestDecl) Span() diag.Span { return n.Sp }

// TypeDecl is a type declaration — codegen emits the Go
// representation of its body: the sealed interface and variant
// structs for a sum type (P0-1), the struct for a record, the alias
// target for an alias. Abstract declarations produce no code.
type TypeDecl struct {
	Sp  diag.Span
	Sym *resolve.Symbol // KindType
	// Exported marks a type the package's .gomi names. Lowering
	// decides it from Env.Exported; codegen emits exported types in
	// PascalCase and implementation-only types in the package-private
	// spelling of decisions/2026-11-30-gomi-type-export-visibility.
	Exported bool
	// Abstract marks a type whose .gomi declaration hides its
	// representation (a bare `type T`). The implementation body is
	// still Body; the flag only controls the generated visibility of
	// representation details such as sum variant structs.
	Abstract bool
	// TypeParams are the declared type parameters in source order —
	// `type Result a e` yields [a, e]. Nil for monomorphic types.
	TypeParams []*types.Var
	Body       TypeBody
}

func (*TypeDecl) isDecl()           {}
func (n *TypeDecl) Span() diag.Span { return n.Sp }

// TypeBody is the body of a TypeDecl. The interface is sealed: every
// variant is declared in this package and type switches over
// TypeBody must end with `default: panic("unreachable")`.
//
//sumtype:decl
type TypeBody interface {
	Span() diag.Span
	isTypeBody()
}

// TField is one payload slot of a variant or one field of a record.
type TField struct {
	Sp    diag.Span
	Name  string          // field name; "" for positional payload
	Label string          // non-empty for `~name` labeled parameters
	Index int             // position in the constructor / record
	Sym   *resolve.Symbol // KindField; nil for unnamed positional payload
	Type  types.Type
	Tag   string // record field's Go struct tag; "" when absent
}

// Span returns the field's source span.
func (f TField) Span() diag.Span { return f.Sp }

// TVariant is one constructor of a sum type.
type TVariant struct {
	Sp     diag.Span
	Sym    *resolve.Symbol // KindCtor
	Fields []TField
}

// TSum is a sum-type body — one variant per constructor, emitted as
// the sealed interface plus variant structs of P0-1 (the
// parameter-in-marker-signature form for generic ADTs). The builtin
// Result is not declared through TSum — its flat2 representation is
// fixed.
type TSum struct {
	Sp       diag.Span
	Variants []TVariant
}

func (*TSum) isTypeBody()       {}
func (n *TSum) Span() diag.Span { return n.Sp }

// TRecord is a record-type body — emitted as a struct with named
// fields, or as the Go defined type `type X F` when Defined
// (lower decided the representation via check.DefinedField; codegen
// only renders it).
type TRecord struct {
	Sp      diag.Span
	Fields  []TField
	Defined bool
}

func (*TRecord) isTypeBody()       {}
func (n *TRecord) Span() diag.Span { return n.Sp }

// TAlias is a resolved type alias — emitted as a Go type alias or
// defined type pointing at Type.
type TAlias struct {
	Sp   diag.Span
	Type types.Type
}

func (*TAlias) isTypeBody()       {}
func (n *TAlias) Span() diag.Span { return n.Sp }

// TAbstract is an abstract type (name only — reachable only from
// .gomi signatures). It produces no code.
type TAbstract struct {
	Sp diag.Span
}

func (*TAbstract) isTypeBody()       {}
func (n *TAbstract) Span() diag.Span { return n.Sp }

// Import is one resolved import clause kept on the File for
// reference; the symbol is the bound module (KindModule).
type Import struct {
	Sp   diag.Span
	Path string
	IsGo bool
	Sym  *resolve.Symbol
	// Blank marks `import go _ "path"`: Sym is nil and codegen
	// emits `_ "path"` unconditionally — the clause exists for
	// its side effects or for directive support (//go:embed).
	Blank bool
}

// File is a Core IR file — the unit Validate checks and codegen
// consumes.
type File struct {
	Sp      diag.Span
	Package string
	PkgSp   diag.Span
	Imports []Import
	// SelfImportPath is the Go import path the file's own output
	// package occupies — set for sources compiled into a package
	// the toolchain already has a path for (the stdlib packages).
	// References into that path emit unqualified identifiers: a
	// package never imports itself. Empty for ordinary inputs —
	// codegen cannot know a user file's eventual import path.
	SelfImportPath string
	Decls          []Decl
	// Unit records the package-scope bindings sibling sources of the
	// same compilation unit contribute — the resolve.Files /
	// check.Files shared scope. A Var or FuncRef naming a sibling
	// declaration resolves through the package, not through a local
	// binder: Validate treats these as top-level entries and codegen
	// emits their bare names into the same Go package. Nil for a
	// standalone file. (docs/decisions/2026-11-05-package-compilation-unit.md)
	Unit *UnitScope
	// Tests records whether this file's compilation emits the
	// `_test.go` half (spec section 11.6): `test` declarations and
	// `@test`-marked helpers exist in the output only when set.
	// Codegen reads it to tell a sibling's test-only binding — kept
	// on UnitScope regardless of the mode — from one that will
	// actually emit a Go name.
	Tests bool
	// TestOnlyFile marks a `_test.gom` source. In test mode every
	// declaration belongs to the generated test file rather than to
	// a production half.
	TestOnlyFile bool
	// EqDecls are the generated structural comparators the file's
	// Equal nodes and CallBuiltin{assert_eq} plans call — one per
	// distinct composite type lowering compared. They are emitted
	// after Decls; see EqDecl for why they are not Decls.
	EqDecls []*EqDecl
	// ShowDecls are the generated display functions the file's
	// CallBuiltin{assert_eq} plans render values through — one per
	// distinct assert_eq operand type (docs/design.md section 4.8).
	// They are emitted into the _test.go half after the test
	// declarations; see ShowDecl for why they are not Decls.
	ShowDecls []*ShowDecl
}

// Span returns the whole-file span.
func (f *File) Span() diag.Span { return f.Sp }

// UnitScope carries the bindings a package unit's sibling files
// contribute to the shared top-level scope — facts Validate uses in
// place of re-resolving siblings. lower fills it from
// Env.Siblings; each map holds only what the sibling declarations
// establish (the file's own declarations index from Decls as
// usual).
type UnitScope struct {
	// Vars are sibling package-scope variable symbols — the binders
	// of sibling `let` declarations. A Var naming one is package
	// scope, not unbound.
	Vars map[*resolve.Symbol]bool
	// Types are sibling-declared type names. A sibling
	// `type Unit`/`type Result` shadows the builtins for the whole
	// package, so builtin-shape checks must see these names.
	Types map[string]bool
	// ShowTypes are sibling record/sum type names — the declarations
	// that emit runtime display metadata. Alias and abstract types have
	// no representation metadata of their own.
	ShowTypes map[string]bool
	// TParams is the declared type-parameter arity of sibling
	// functions and constructors, for FuncRef/CtorRef type-argument
	// counts.
	TParams map[*resolve.Symbol]int
	// Decls are the sibling files' package-scope declarations —
	// fn, `let` and type symbols — each carrying the export status
	// the unit's shared .gomi oracle gave it. Codegen claims emitted
	// names for the whole unit's decls in one deterministic order so
	// a sibling reference and the declaring file spell a symbol
	// identically, and so no member's binder can steal a package
	// name a sibling declared (docs/decisions/
	// 2026-11-05-package-compilation-unit.md section 3).
	Decls []UnitDecl
	// Sums are the sibling files' sum type declarations: Gom type
	// name → its variant constructor symbols, in declaration order.
	// `Types` carries only the type's own name, but a sibling
	// `type T = | Some` also emits a `T_Some`-shaped struct and an
	// `isT` marker name into the shared package — codegen claims
	// those so a collision surfaces instead of broken Go.
	Sums map[string][]UnitVariant
	// ForeignSums are the imported packages' exported sum type
	// declarations, keyed as import path + "\x00" + type name so two
	// imported packages can declare the same type name. Their variant
	// shapes let constructor metadata cover a concrete instantiation
	// that occurs only in a type expression, with no constructor use.
	ForeignSums map[string][]UnitVariant
	// Tests are the sibling files' emitted test-function base names
	// (core.TestFuncBase of each `test "name"`). Two files of one
	// package declaring the same test name would emit the same
	// `func TestX` into one Go package — codegen suffixes the base
	// with the file tag when this set names it.
	Tests map[string]bool
}

// UnitDecl is a sibling package-scope declaration fact: the declared
// symbol plus whether the package's .gomi exports it. For a type
// symbol, Abstract records whether the interface hides the type's
// representation; it is meaningless for value declarations.
type UnitDecl struct {
	Sym      *resolve.Symbol
	Exported bool
	Abstract bool
	// Entry marks a sibling `fn main () -> Unit` in `package main`
	// — the package's entry point. Codegen keeps its emitted name
	// `main` (it emits `func main()` by contract) instead of the
	// reserved-name escape other `main`/`init` declarations take.
	Entry bool
}

// UnitVariant is a sibling sum variant constructor fact. The symbol
// carries the constructor's KindCtor identity; its owner type is the
// Sums map key. TypeParams and Fields carry the declared payload shape
// so codegen can instantiate constructor metadata for a concrete use
// in another file of the same package unit.
type UnitVariant struct {
	Sym        *resolve.Symbol
	TypeParams []*types.Var
	Fields     []TField
}

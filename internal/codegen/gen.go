package codegen

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"hash/fnv"
	"sort"
	"strings"

	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/types"
)

// Module paths of the support packages generated code imports. The
// stdlib packages are the Go-side representations of the builtin
// types (docs/design.md section 4.6).
const (
	rtPath       = "github.com/podhmo/gom/rt"
	testutilPath = "github.com/podhmo/gom/rt/testutil"
	resultPath   = "github.com/podhmo/gom/stdlib/result"
	optionPath   = "github.com/podhmo/gom/stdlib/option"
	listPath     = "github.com/podhmo/gom/stdlib/list"
)

// ctorDecl records a locally declared variant constructor: the type
// it belongs to and its payload fields, so applications and tests can
// render Type_Ctor struct literals with the right field names.
type ctorDecl struct {
	typeName string
	fields   []core.TField
}

// typeVisibility is the .gomi-derived visibility of one local unit
// type. Abstract matters only to representation details: an exported
// transparent sum keeps exported variant structs, while an exported
// abstract sum's variants are package-private.
type typeVisibility struct {
	exported bool
	abstract bool
}

// gen is the per-file generator state. It owns the output buffer, the
// import table, the name map, and the local declaration indexes.
type gen struct {
	li   *diag.LineIndex
	fset *token.FileSet
	buf  bytes.Buffer

	// imports maps a Go import path to the local name bound for it,
	// and names does the reverse for collision checks.
	imports map[string]string
	inames  map[string]bool

	// names is the resolved symbol → emitted identifier cache.
	names map[*resolve.Symbol]string
	// used is every identifier taken in the file (decls, binders,
	// temps) so fresh temps and import bindings cannot collide.
	used map[string]bool
	// pused is the package-scope subset — declared type, function
	// and variable names. A binder may not reuse these: the local
	// would shadow the decl for every reference inside its scope.
	pused map[string]bool
	// fnames is the binder-name set of the declaration being
	// indexed — binder identifiers need only differ inside their
	// own emitted function, so the set resets per declaration.
	fnames map[string]bool

	ctors  map[*resolve.Symbol]*ctorDecl // locally declared variants
	localT map[string]bool               // Gom type names declared in this package unit

	// typeFacts/typeNames are the unit's .gomi-derived type visibility
	// and the final emitted type identifier for each local Gom type
	// name. variantNames does the same for local unit sum variant
	// structs. types.Con carries no symbol, so type references resolve
	// through the package-unique Gom name; constructor nodes do carry
	// their symbol and use variantNames directly.
	typeFacts    map[string]typeVisibility
	typeNames    map[string]string
	variantNames map[*resolve.Symbol]string

	// exported is the package's public surface — the decl symbols
	// lowering flagged Exported (spec section 5): they emit
	// capitalized identifiers where private decls stay camelCase.
	exported map[*resolve.Symbol]bool
	// entry is the unit's entry-point symbols — `fn main () -> Unit`
	// in `package main`, from the file's own FuncDecls and from
	// sibling UnitDecls: they keep the emitted name `main` while
	// every other `main`/`init` package decl escapes (pkgReserved).
	entry map[*resolve.Symbol]bool

	// selfPath is the file's own Go import path (core.File's
	// SelfImportPath): references into it emit bare identifiers
	// because a package never imports itself. Empty for ordinary
	// inputs, which never collide with a toolchain-known path.
	selfPath string

	// testTag is the file's fnv32a path tag — the suffix a
	// sibling-colliding test name takes (testCollide names the
	// colliding emitted bases, from f.Unit.Tests).
	testTag     string
	testCollide map[string]bool

	fileImports []core.Import // the file's resolved imports (alias lookup)

	// needBlankEmbed marks a `//go:embed` emission: render adds
	// `_ "embed"` unless the file already imports the package.
	needBlankEmbed bool

	// blankImports are the paths of `import go _ "path"` clauses —
	// emitted as `_ "path"` lines beside the named imports. Kept
	// out of imports: a path that is both blank- and named-imported
	// needs its named alias for references, not `_`.
	blankImports map[string]bool

	testFn       *core.Func // the test's fn: escapes targeting it call t.Errorf
	testDeclName string     // the source test name used as snapshot namespace
	testTName    string     // the lexical *testing.T identifier in scope ("t" or a helper's hidden parameter)

	// showInitTypes are the unit type names whose registration functions
	// a generic runtime-display function calls before rendering.
	showInitTypes []string

	// depth is the current indentation level, pendingIndent marks a
	// fresh output line whose first write must pad. Statements are
	// emitted already-indented because a `//line` directive — which
	// is only recognized at column 1 — pins the next line's column
	// and gofmt will not re-indent it.
	depth         int
	pendingIndent bool

	// emitLog is the ledger of package-scope emitted names — the
	// generated-name listing `gom dump -phase=emit` renders.
	// emitOwner maps an emitted identifier to its first claimant;
	// emitDiags collects the collision warnings the ledger reports
	// (duplicate claims, suffix evictions) when reportEmit is on —
	// only the main gen reports, but both gens build the ledger
	// (the test gen's testName checks owners too).
	emitLog    []emitRecord
	emitOwner  map[string]emitRecord
	emitDiags  diag.List
	reportEmit bool

	// marks collects the span of every `//gomsrc` sentinel in
	// emission order; the sentinel carries its index so spliceLines
	// can pair each spliced `//line` directive with the span it maps
	// (docs/design.md section 2.2's correspondence table).
	marks []diag.Span

	// varSubst is the stack of per-case atom substitutions used by
	// emission-time copy elision. A substitution only rewrites the
	// rendering of a Core Var; the Core IR itself stays unchanged.
	varSubst []map[*resolve.Symbol]func() ast.Expr

	// curSpan is the .gom span the next emitted line belongs to —
	// set by line at each construct head and re-pinned by pad on
	// every fresh line, so a single .gom line expanding to several
	// generated lines cannot drift the `//line` counter onto
	// unrelated source lines. spanStack restores the enclosing
	// construct's span when a `{`-block closes: `}` and the lines
	// after it belong to the outer construct, not the last inner
	// statement.
	curSpan   diag.Span
	spanStack []diag.Span
}

func (g *gen) pushVarSubst(subst map[*resolve.Symbol]func() ast.Expr) {
	g.varSubst = append(g.varSubst, subst)
}

func (g *gen) popVarSubst() {
	g.varSubst = g.varSubst[:len(g.varSubst)-1]
}

func (g *gen) varSubstitution(sym *resolve.Symbol) (ast.Expr, bool) {
	for i := len(g.varSubst) - 1; i >= 0; i-- {
		if f, ok := g.varSubst[i][sym]; ok {
			return f(), true
		}
	}
	return nil, false
}

func newGen(li *diag.LineIndex) *gen {
	return &gen{
		li:   li,
		fset: token.NewFileSet(),
		// The buffer's first line is a fresh line like any other —
		// pendingIndent starts set so its pad pins and indents it.
		pendingIndent: true,
		imports:       map[string]string{},
		blankImports:  map[string]bool{},
		inames:        map[string]bool{},
		names:         map[*resolve.Symbol]string{},
		used:          map[string]bool{},
		pused:         map[string]bool{},
		ctors:         map[*resolve.Symbol]*ctorDecl{},
		localT:        map[string]bool{},
		typeFacts:     map[string]typeVisibility{},
		typeNames:     map[string]string{},
		variantNames:  map[*resolve.Symbol]string{},
		exported:      map[*resolve.Symbol]bool{},
		entry:         map[*resolve.Symbol]bool{},
		emitOwner:     map[string]emitRecord{},
	}
}

// indexDecls builds the local declaration indexes: every declared
// name, every local variant constructor, and every local type name —
// used names block fresh temps, local types shadow the builtin map.
// Package-scope claiming is unit-wide: f.Unit.Decls carries the
// sibling files' value and type declarations (with their interface
// visibility), so every member file of a package unit resolves a
// declaration symbol to the same emitted identifier, and no member's
// binder or temp can steal a package name a sibling declared.
func (g *gen) indexDecls(f *core.File) {
	// The public surface is settled before any name is claimed:
	// exported decls claim their capitalized identifier. Sibling
	// decls' export status arrives on the node — the oracle is
	// package-keyed, so every member records the same set.
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *core.FuncDecl:
			if d.Sym != nil && d.Exported {
				g.exported[d.Sym] = true
			}
			if d.Sym != nil && d.IsEntry {
				g.entry[d.Sym] = true
			}
		case *core.VarDecl:
			if d.Sym != nil && d.Exported {
				g.exported[d.Sym] = true
			}
		case *core.TypeDecl:
			if d.Sym != nil && d.Exported {
				g.exported[d.Sym] = true
			}
		case *core.TestDecl:
			// test functions are named from d.Name, deduplicated later
		default:
			panic("unreachable")
		}
	}
	if u := f.Unit; u != nil {
		for _, d := range u.Decls {
			if d.Sym != nil && d.Exported {
				g.exported[d.Sym] = true
			}
			if d.Sym != nil && d.Entry {
				g.entry[d.Sym] = true
			}
		}
	}

	// Type names are claimed before every value name. Public types keep
	// the exported verbatim contract; implementation-only types use the
	// package-private spelling and take the deterministic numeric suffix
	// other private declarations use when two emitted bases collide.
	type typeRow struct {
		sym      *resolve.Symbol
		name     string
		exported bool
		abstract bool
		show     bool
		sum      bool
		base     string
		sp       diag.Span
		sibling  bool
	}
	var types []typeRow
	seenType := map[string]bool{}
	addType := func(row typeRow) {
		if row.sym == nil || seenType[row.name] {
			return
		}
		seenType[row.name] = true
		if row.exported {
			row.base = g.safeIdent(exportName(row.name))
		} else {
			row.base = g.safeIdent(core.PrivateTypeName(row.name))
			if row.base == "main" || row.base == "init" {
				row.base += "1"
			}
		}
		types = append(types, row)
	}
	for _, d := range f.Decls {
		td, ok := d.(*core.TypeDecl)
		if !ok || td.Sym == nil {
			continue
		}
		row := typeRow{sym: td.Sym, name: td.Sym.Name,
			exported: td.Exported, abstract: td.Abstract,
			sp: td.Sym.DefSpan()}
		switch td.Body.(type) {
		case *core.TRecord:
			row.show = true
		case *core.TSum:
			row.show = true
			row.sum = true
		case *core.TAlias, *core.TAbstract:
			// no representation metadata of their own
		default:
			panic("unreachable")
		}
		addType(row)
	}
	if u := f.Unit; u != nil {
		for _, d := range u.Decls {
			if d.Sym == nil || d.Sym.Kind != resolve.KindType {
				continue
			}
			addType(typeRow{sym: d.Sym, name: d.Sym.Name,
				exported: d.Exported, abstract: d.Abstract,
				show: u.ShowTypes[d.Sym.Name], sum: len(u.Sums[d.Sym.Name]) > 0,
				sibling: true})
		}
	}
	sort.Slice(types, func(i, j int) bool {
		if types[i].base != types[j].base {
			return types[i].base < types[j].base
		}
		return types[i].name < types[j].name
	})
	for _, row := range types {
		name := row.base
		if row.exported {
			g.claimVerbatim(row.sym, name)
		} else {
			name = g.claimBase(row.sym, row.base, g.pused, g.pused)
		}
		g.typeFacts[row.name] = typeVisibility{exported: row.exported, abstract: row.abstract}
		g.typeNames[row.name] = name
		g.localT[row.name] = true
		g.recordEmit(emitRecord{kind: emitType, gomName: row.name,
			name: name, base: row.base, sp: row.sp, sibling: row.sibling})
		if row.show {
			g.showInitTypes = append(g.showInitTypes, name)
		}
		if row.sum {
			m := markerName(name)
			g.recordEmit(emitRecord{kind: emitMarker, gomName: row.name,
				name: m, base: m, sp: row.sp, sibling: row.sibling})
		}
	}

	// Variant structs claim next. A transparent public sum keeps the
	// exported Type_Ctor spelling; an implementation-only or interface-
	// abstract sum lowers the same spelling's first letter and uses the
	// suffix escape on collisions.
	type variantRow struct {
		sym      *resolve.Symbol
		typeName string
		exported bool
		base     string
		sp       diag.Span
		sibling  bool
	}
	var variants []variantRow
	addVariant := func(owner *core.TypeDecl, tname string, sym *resolve.Symbol, sp diag.Span, sibling bool) {
		if sym == nil {
			return
		}
		vis := g.typeFacts[tname]
		exported := vis.exported && !vis.abstract
		typeBase := g.typeNames[tname]
		if typeBase == "" {
			typeBase = exportName(tname)
		}
		base := typeBase + "_" + exportName(sym.Name)
		if !exported {
			base = core.UnexportedName(base)
		}
		base = g.safeIdent(base)
		variants = append(variants, variantRow{sym: sym, typeName: tname,
			exported: exported, base: base, sp: sp, sibling: sibling})
	}
	for _, d := range f.Decls {
		td, ok := d.(*core.TypeDecl)
		if !ok || td.Sym == nil {
			continue
		}
		sum, ok := td.Body.(*core.TSum)
		if !ok {
			continue
		}
		for i := range sum.Variants {
			v := &sum.Variants[i]
			if v.Sym == nil {
				continue
			}
			g.ctors[v.Sym] = &ctorDecl{typeName: td.Sym.Name, fields: v.Fields}
			addVariant(td, td.Sym.Name, v.Sym, v.Sym.DefSpan(), false)
		}
	}
	if u := f.Unit; u != nil {
		var sumNames []string
		for tname := range u.Sums {
			sumNames = append(sumNames, tname)
		}
		sort.Strings(sumNames)
		for _, tname := range sumNames {
			for _, v := range u.Sums[tname] {
				addVariant(nil, tname, v.Sym, diag.Span{}, true)
			}
		}
	}
	sort.Slice(variants, func(i, j int) bool {
		if variants[i].base != variants[j].base {
			return variants[i].base < variants[j].base
		}
		ki := variants[i].typeName + "." + variants[i].sym.Name
		kj := variants[j].typeName + "." + variants[j].sym.Name
		return ki < kj
	})
	for _, row := range variants {
		name := row.base
		if row.exported {
			g.claimVerbatim(row.sym, name)
		} else {
			name = g.claimBase(row.sym, row.base, g.pused, g.pused)
		}
		g.variantNames[row.sym] = name
		g.recordEmit(emitRecord{kind: emitVariant,
			gomName: row.typeName + "." + row.sym.Name,
			name:    name, base: row.base, sp: row.sp, sibling: row.sibling})
	}

	if u := f.Unit; u != nil && len(u.Tests) > 0 {
		// A test name a sibling file also declares takes the file
		// tag — the fnv32a-of-path convention the lowering temps
		// use — so the two `func TestX` emissions cannot collide in
		// the shared Go package.
		h := fnv.New32a()
		_, _ = h.Write([]byte(f.Sp.File))
		g.testTag = fmt.Sprintf("%08x", h.Sum32())
		g.testCollide = u.Tests
	}

	// Type registration functions are internal package-scope names too:
	// claim them before user values so a collision cannot silently remove
	// the registration call generic runtime display relies on.
	{
		seen := map[string]bool{}
		var names []string
		for _, name := range g.showInitTypes {
			anchor := showInitName(name)
			if !seen[anchor] {
				seen[anchor] = true
				names = append(names, name)
				g.pused[anchor] = true
				g.used[anchor] = true
			}
		}
		sort.Strings(names)
		g.showInitTypes = names
	}

	// Every package-scope value symbol of the unit claims its
	// emitted name in one canonical order — sorted by (emitted base,
	// Gom name), not declaration order — so the claiming sequence is
	// identical in every member file even when distinct Gom names
	// map to the same emitted base (`my_fn` vs `myFn`). Gom names
	// are package-unique (E0202), making the order total.
	type pkgSym struct {
		sym  *resolve.Symbol
		kind emitKind
	}
	var pkgSyms []pkgSym
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *core.FuncDecl:
			if d.Sym != nil && !(d.Sym.TestOnly && !f.Tests) {
				pkgSyms = append(pkgSyms, pkgSym{d.Sym, emitFunc})
			}
		case *core.VarDecl:
			if d.Sym != nil && !(d.Sym.TestOnly && !f.Tests) {
				pkgSyms = append(pkgSyms, pkgSym{d.Sym, emitVar})
			}
		case *core.TypeDecl, *core.TestDecl:
			// not package-scope value symbols
		default:
			panic("unreachable")
		}
	}
	if u := f.Unit; u != nil {
		for _, d := range u.Decls {
			if d.Sym != nil {
				if d.Sym.Kind == resolve.KindType {
					continue // already claimed in the type pass
				}
				if d.Sym.TestOnly && !f.Tests {
					// A sibling's `@test` helper emits only into
					// that file's _test.go half — absent from a
					// `gom build` output, it must not claim names.
					continue
				}
				kind := emitVar
				if d.Sym.Kind == resolve.KindFunc {
					kind = emitFunc
				}
				pkgSyms = append(pkgSyms, pkgSym{d.Sym, kind})
			}
		}
	}
	sort.Slice(pkgSyms, func(i, j int) bool {
		if bi, bj := g.declBase(pkgSyms[i].sym), g.declBase(pkgSyms[j].sym); bi != bj {
			return bi < bj
		}
		return pkgSyms[i].sym.Name < pkgSyms[j].sym.Name
	})
	for _, ps := range pkgSyms {
		g.declSymName(ps.sym, ps.kind)
	}
	// Every binder anywhere also blocks temp naming. Binder names
	// dedup inside their own declaration only — the emitted Go
	// function's scope: `let x` in f and `let x` in g never share a
	// block, so both stay `x`.
	for _, d := range f.Decls {
		if fd, ok := d.(*core.FuncDecl); ok && fd.Extern {
			// Extern parameters have no generated body or binder —
			// they describe the backing's ABI only, so they must not
			// evict user names in the implementation files.
			continue
		}
		g.fnames = map[string]bool{}
		if fd, ok := d.(*core.FuncDecl); ok && fd.Sym != nil && fd.Sym.TestContext {
			// The hidden test-context parameter is not a Core binder,
			// but it shares the Go function's scope. Reserve its
			// fixed name before user binders claim names.
			g.fnames["gomTestT"] = true
		}
		walkDeclBinders(d, func(b *core.Bind) {
			if b != nil && !b.Discard && b.Sym != nil {
				g.bindSymName(b.Sym)
			}
		})
	}
	g.fnames = nil
	// Generated comparators claim package-scope names — both halves
	// resolve the same symbols, so a test body's `gomEqN` call names
	// the function the main half emits. Generated display functions
	// are the test half's counterpart.
	for _, d := range f.EqDecls {
		if d.Sym != nil {
			g.declSymName(d.Sym, emitInternal)
		}
	}
	for _, d := range f.ShowDecls {
		if d.Sym != nil {
			g.declSymName(d.Sym, emitInternal)
		}
	}
}

// claimVerbatim registers a fixed package-scope type identifier.
// Public type and transparent public variant names are part of the
// generated Go surface, so they do not suffix: a duplicate is E0608
// and the output is withheld rather than silently renamed.
func (g *gen) claimVerbatim(sym *resolve.Symbol, name string) {
	if _, ok := g.names[sym]; !ok {
		g.names[sym] = name
	}
	g.pused[name] = true
	g.used[name] = true
}

// --- names ---

// symName returns the emitted identifier for a top-level or value
// symbol (no package qualification — callers add it). Every symbol
// the file can reference is pre-resolved by indexDecls, so calls
// during emission hit the cache; the fallback (an unregistered or
// foreign symbol) dedups against the whole file's identifiers, the
// conservative choice.
func (g *gen) symName(sym *resolve.Symbol) string {
	return g.claim(sym, g.used, g.used)
}

// declSymName resolves a package-level symbol — a FuncDecl or
// VarDecl name. Only other package names block: a same-named binder
// is mangled instead (bindSymName), and even without mangling the
// decl could not be referenced inside the binder's scope anyway
// (Gom shadowing). A decl colliding with a pkgReserved name —
// `init` or `main` — escapes with `_` unless it is the unit's
// entry point, which emits `func main()` by contract.
func (g *gen) declSymName(sym *resolve.Symbol, kind emitKind) string {
	base := g.declBase(sym)
	if pkgReserved[base] && !g.entry[sym] {
		base += "_"
	}
	n := g.claimBase(sym, base, g.pused, g.pused)
	g.recordEmit(emitRecord{kind: kind, gomName: sym.Name,
		name: n, base: base, sp: sym.DefSpan()})
	return n
}

// bindSymName resolves a binder inside the declaration being
// indexed. Distinct symbols sharing a Gom name — a shadowing
// `let x = x + 1`, a case bind reusing a parameter's name — are
// disambiguated with a numeric suffix (`x`, `x1`, `x2`) assigned in
// walk order (params first, then lets as written): a second `x :=`
// in one Go block is a redeclaration error.
func (g *gen) bindSymName(sym *resolve.Symbol) string {
	return g.claim(sym, g.fnames, g.fnames, g.pused)
}

// declBase is the emitted-identifier stem of a package-level symbol:
// the capitalized export name for .gomi members, the value name
// otherwise. It is the sort key of the unit's canonical claiming
// order — and claim's base, so the two never disagree.
func (g *gen) declBase(sym *resolve.Symbol) string {
	if g.exported[sym] {
		// .gomi members emit with a capital letter (spec section
		// 5): `fn is_some` → `IsSome`.
		return g.safeIdent(exportName(sym.Name))
	}
	return g.safeIdent(valueName(sym.Name))
}

// claim resolves sym to its emitted identifier, choosing the first
// candidate not taken in any blocks set and registering it in mark
// and in the file-wide used set.
func (g *gen) claim(sym *resolve.Symbol, mark map[string]bool, blocks ...map[string]bool) string {
	return g.claimBase(sym, g.declBase(sym), mark, blocks...)
}

// claimBase is claim with a caller-chosen base — declSymName needs
// it for the pkgReserved escape, which must not leak into the sort
// key and binder stems declBase serves elsewhere.
func (g *gen) claimBase(sym *resolve.Symbol, base string, mark map[string]bool, blocks ...map[string]bool) string {
	if n, ok := g.names[sym]; ok {
		return n
	}
	n := base
outer:
	for i := 1; ; i++ {
		for _, s := range blocks {
			if s[n] {
				n = base + itoa(i)
				continue outer
			}
		}
		break
	}
	g.names[sym] = n
	mark[n] = true
	g.used[n] = true
	return n
}

// bindName resolves a binder to its identifier, `_` for discards.
// It registers non-discard names in used so temps cannot collide.
func (g *gen) bindName(b *core.Bind) string {
	if b.Discard {
		return "_"
	}
	return g.symName(b.Sym)
}

// typeDeclName is the emitted base of a declared type. Public types
// keep the exported spelling; implementation-only types lower its
// first letter under the .gomi visibility contract.
func (g *gen) typeDeclName(sym *resolve.Symbol) string {
	if g.exported[sym] {
		return exportName(sym.Name)
	}
	return core.PrivateTypeName(sym.Name)
}

// typeName renders a declared type's name from its symbol.
func (g *gen) typeName(sym *resolve.Symbol) string {
	if n, ok := g.names[sym]; ok {
		return n
	}
	n := g.typeDeclName(sym)
	g.names[sym] = n
	return n
}

// --- imports ---

// imp returns the local name bound to path, registering the import on
// first use. The preferred name is taken from the file's import
// clause when present, else the path's base; a collision with an
// identifier used in the file adds a trailing `_` until unique.
func (g *gen) imp(path string) string {
	if n, ok := g.imports[path]; ok {
		return n
	}
	name := g.importAlias(path)
	for g.used[name] || g.inames[name] {
		name += "_"
	}
	g.imports[path] = name
	g.inames[name] = true
	return name
}

// importAlias finds the preferred local name for path: the bound
// module name when the file imports it explicitly, else the path
// base.
func (g *gen) importAlias(path string) string {
	for _, im := range g.fileImports {
		if im.Path == path && im.Sym != nil && im.Sym.Name != "" {
			return im.Sym.Name
		}
	}
	return pathBase(path)
}

func pathBase(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		p = p[i+1:]
	}
	return p
}

// pkgQual renders `pkg.` for the given import path — or the empty
// qualifier for the file's own package, which never imports itself
// (a stdlib package referencing its own representation).
func (g *gen) pkgQual(path string) string {
	if path != "" && path == g.selfPath {
		return ""
	}
	return g.imp(path) + "."
}

// qualIdent renders an imported-package-qualified identifier —
// `pkg.Name` — or a bare `Name` when path is the file's own import
// path.
func (g *gen) qualIdent(path, name string) ast.Expr {
	if path != "" && path == g.selfPath {
		return ast.NewIdent(name)
	}
	return &ast.SelectorExpr{X: ast.NewIdent(g.imp(path)), Sel: ast.NewIdent(name)}
}

// --- output helpers ---

// line sets the span the following emitted lines belong to. pad
// re-pins every fresh line to curSpan, so the `//line` directive
// each line carries names its own .gom position instead of
// drifting forward from the construct head's anchor.
func (g *gen) line(sp diag.Span) {
	if !sp.Valid() {
		return
	}
	g.curSpan = sp
}

// pad writes the current indentation once at the start of a fresh
// output line — and first emits the `//gomsrc` sentinel pinning
// the line to curSpan. A real `//line` directive can only be
// written at column 1 *and* gofmt will not indent the line
// following one, so the directive is spliced in after
// format.Source — the sentinel is an ordinary comment that formats
// normally and is then replaced textually (see render in
// codegen.go).
func (g *gen) pad() {
	if !g.pendingIndent {
		return
	}
	g.mark()
	for i := 0; i < g.depth; i++ {
		g.buf.WriteByte('\t')
	}
	g.pendingIndent = false
}

// mark emits the `//gomsrc` sentinel pinning the next line to
// curSpan — called for every line head, including the continuation
// lines a multi-line go/printer emission writes directly.
func (g *gen) mark() {
	if g.curSpan.Valid() {
		idx := len(g.marks)
		g.marks = append(g.marks, g.curSpan)
		fmt.Fprintf(&g.buf, "//gomsrc:%d:%d:%s\n", idx, g.li.Pos(g.curSpan.Start).Line, g.curSpan.File)
	}
}

// raw writes text verbatim, padding a fresh line first.
func (g *gen) raw(s string) { g.pad(); g.buf.WriteString(s) }

// nl ends the output line; the next write pads to depth.
func (g *gen) nl() { g.buf.WriteByte('\n'); g.pendingIndent = true }

// expr renders a go/ast expression with go/printer. The printer
// writes multi-line nodes — a curried function literal's body and
// braces, for one — without pad ever seeing those line heads, so
// the chunk is buffered and each continuation line gets its own
// sentinel: a line written without a pin would drift onto the
// .gom line after the expression's construct.
func (g *gen) expr(e ast.Expr) {
	g.pad()
	var eb bytes.Buffer
	if err := printer.Fprint(&eb, g.fset, e); err != nil {
		panic(fmt.Sprintf("codegen: printing %T: %v", e, err))
	}
	b := eb.Bytes()
	for len(b) > 0 {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			g.buf.Write(b)
			break
		}
		g.buf.Write(b[:i])
		b = b[i+1:]
		if len(b) > 0 {
			g.buf.WriteByte('\n')
			g.mark()
		}
	}
}

// typ renders a go/ast type expression with go/printer.
func (g *gen) typ(e ast.Expr) { g.expr(e) }

// open writes ` {`, ends the line, and increases the depth. The
// enclosing span is stacked so close can restore it — lines inside
// the block re-pin to their own constructs.
func (g *gen) open() {
	g.spanStack = append(g.spanStack, g.curSpan)
	g.raw(" {")
	g.nl()
	g.depth++
}

// popSpan restores the span in force when the current `{`-block
// opened; open and close are always paired.
func (g *gen) popSpan() {
	if n := len(g.spanStack); n > 0 {
		g.curSpan = g.spanStack[n-1]
		g.spanStack = g.spanStack[:n-1]
	}
}

// close decreases the depth and writes `}` on its own line. The
// enclosing span is restored first, so the `}` pins to the
// construct it closes rather than to its last inner statement.
func (g *gen) close() {
	g.depth--
	g.popSpan()
	g.raw("}")
	g.nl()
}

// closeInline decreases the depth and writes `}` without a newline
// — for `}()` and the tail of an inline function literal.
func (g *gen) closeInline() { g.depth--; g.popSpan(); g.raw("}") }

// midElse closes a block and opens the `else` on the same line.
func (g *gen) midElse() {
	g.depth--
	g.popSpan()
	g.raw("} else {")
	g.nl()
	g.depth++
	// The else-body's own close pops to this same enclosing span.
	g.spanStack = append(g.spanStack, g.curSpan)
}

// caseLabel writes a `case x:`/`default:` label at the switch's own
// depth and indents the arm body below it.
func (g *gen) caseLabel(f func()) {
	g.depth--
	f()
	g.raw(":")
	g.nl()
	g.depth++
}

// --- builtin type map ---

// builtinCon maps the builtin-scope constructor names to their Go
// representation kind. Lookup happens only when the name is not
// declared locally in the file.
func builtinConKind(name string) conKind {
	switch name {
	case "Unit":
		return conUnit
	case "Bool":
		return conSimple
	case "Int", "Int64":
		return conInt64
	case "Int32":
		return conSimple
	case "Uint", "Uint64":
		return conUint64
	case "Byte":
		return conSimple
	case "Float", "Float32":
		return conSimple
	case "Char":
		return conSimple
	case "String":
		return conSimple
	case "GoError":
		return conError
	case "List":
		return conList
	case "Option":
		return conOption
	case "Result":
		return conResult
	case "Ref":
		return conPtr
	case "Array":
		return conSlice
	case "Ptr":
		return conPtr
	case "Chan":
		return conChan
	case "RecvChan":
		return conRecvChan
	case "SendChan":
		return conSendChan
	case "Task":
		return conTask
	case "Scope":
		return conScope
	case "View":
		return conView
	default:
		return conOther
	}
}

type conKind int

const (
	conOther    conKind = iota // not a builtin: local or qualified type
	conUnit                    // struct{}
	conSimple                  // bool / int32 / float64 / rune / string
	conInt64                   // int64
	conUint64                  // uint64
	conError                   // error
	conList                    // list.List[A]
	conOption                  // option.Option[A]
	conResult                  // result.Result[T, E]
	conPtr                     // *T
	conSlice                   // []T
	conChan                    // chan T
	conRecvChan                // <-chan T
	conSendChan                // chan<- T
	conTask                    // rt.Task[A]
	conView                    // list.View[A]
	conScope                   // *rt.Scope
)

// letConv is the conversion a `name := rhs` let needs when the RHS's
// own Go type is narrower than the binder's declared type — `:=`
// re-infers from the RHS, so the declared spelling must appear
// explicitly as `name := T(rhs)`. Two RHS shapes mislead it:
//
//   - an untyped integer constant: `x := 6 * 7` binds `int`, not the
//     `int64` Gom Int maps to (intLitConv — Go adapts untyped
//     constants at every other position, but `:=` locks the
//     default in);
//   - a sealed-ADT constructor application: `x := Shape_C{..}` binds
//     the concrete variant struct, not the ADT interface the binder
//     declares — `x == y` between two such variables then compares
//     different concrete types, and a type switch on one is not
//     compilable Go ("x is not an interface"). The emitted
//     conversion names the ADT interface: `x := Shape(Shape_C{..})`.
//     The builtin Result representation emits constructor *calls*
//     (result.Ok(...)) whose Go type already is the declared type —
//     no conversion.
//
// nil for unaffected RHS shapes.
func (g *gen) letConv(t types.Type, x core.Expr) ast.Expr {
	if s := g.intLitConv(t, x); s != "" {
		return ast.NewIdent(s)
	}
	if ca, ok := x.(*core.CtorApp); ok && !(isResultCon(ca.Type()) && !g.localT["Result"]) {
		return g.goType(t)
	}
	return nil
}

// intLitConv is the conversion a `name := rhs` let needs when the
// binder's type is an integer whose Go literal default differs and
// the RHS is an untyped constant expression (`x := 6 * 7` would
// bind `int`, not the `int64`/`int32` the type says — Go adapts
// untyped constants at every other position, but `:=` locks the
// default in). Empty for unaffected types or a typed RHS. Float is
// *not* here: an integral untyped constant under a Float binder is
// typed per literal in lit() instead — a whole-RHS `float64(...)`
// wrap would turn `1/2` into Go integer division (`0`, not `0.5`).
func (g *gen) intLitConv(t types.Type, x core.Expr) string {
	if !untypedConst(x) {
		return ""
	}
	c, ok := types.Chase(t).(*types.Con)
	if !ok || c.Qual != "" || g.localT[c.Name] {
		return ""
	}
	switch c.Name {
	case "Int", "Int64":
		return "int64"
	case "Uint", "Uint64":
		return "uint64"
	case "Int32":
		return "int32"
	}
	return ""
}

// floatTyped reports whether t is a builtin float constructor —
// the check that lets lit() materialize `float64(...)` or
// `float32(...)` around an integer-spelled literal. A file-local
// `type Float`/`type Float32` ADT shadows the builtin name and
// cannot type a numeric literal anyway.
func (g *gen) floatTyped(t types.Type) bool {
	c, ok := types.Chase(t).(*types.Con)
	return ok && c.Qual == "" && (c.Name == "Float" || c.Name == "Float32") && !g.localT[c.Name]
}

// untypedConst reports whether a core expr emits as a Go untyped
// constant expression: literals, unary ops, and binary ops composed
// entirely of them. Every other node emits a value with a concrete
// type, so `:=` over it is already safe.
//
// Keep this node-shape table in step with lower.litFoldDiverges's
// op/type table (internal/lower/expr.go): they are the two
// enumerations of "what emits a Go constant expression". A new
// constant-shaped core node or a new fold-divergent op must be
// reflected in both.
func untypedConst(x core.Expr) bool {
	switch e := x.(type) {
	case *core.Lit:
		return true
	case *core.Unary:
		return untypedConst(e.X)
	case *core.Binary:
		return untypedConst(e.X) && untypedConst(e.Y)
	case *core.Var, *core.FuncRef, *core.CtorRef, *core.GoFuncRef,
		*core.FieldGet, *core.FieldSet, *core.CallDirect, *core.CallFunc,
		*core.CallGo, *core.CallBuiltin, *core.CtorApp, *core.Equal,
		*core.TupleNew, *core.ListNew, *core.RecordNew,
		*core.RecordUpdate, *core.Conv, *core.Closure, *core.GoFunc, *core.Uncurry, *core.If,
		*core.Match, *core.SelectExpr, *core.Spawn, *core.ForRange,
		*core.TailCall, *core.EscapeResult, *core.EscapeCall,
		*core.ResultFromGo, *core.OptionFromGo, *core.TupleFromGo,
		*core.ErrorFromGo, *core.Defer, *core.TryAs:
		return false
	default:
		panic("unreachable")
	}
}

// simpleBuiltinName gives the Go identifier for the conSimple kinds.
func simpleBuiltinName(name string) string {
	switch name {
	case "Bool":
		return "bool"
	case "Int32":
		return "int32"
	case "Byte":
		return "byte"
	case "Float":
		return "float64"
	case "Float32":
		return "float32"
	case "Char":
		return "rune"
	case "String":
		return "string"
	default:
		panic("unreachable")
	}
}

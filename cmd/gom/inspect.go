package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
	gomstd "github.com/podhmo/gom/internal/stdlib"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
)

type inspectPos struct {
	Line   int `json:"line"`
	Col    int `json:"col"`
	Offset int `json:"offset"`
}

type inspectSpan struct {
	File  string     `json:"file"`
	Start inspectPos `json:"start"`
	End   inspectPos `json:"end"`
}

type inspectSymbol struct {
	Name       string       `json:"name"`
	Kind       string       `json:"kind"`
	Definition *inspectSpan `json:"definition,omitempty"`
}

type inspectLocation struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

type inspectLocations []inspectLocation

func (l *inspectLocations) String() string {
	if l == nil || len(*l) == 0 {
		return ""
	}
	parts := make([]string, 0, len(*l))
	for _, loc := range *l {
		parts = append(parts, fmt.Sprintf("%s:%d:%d", loc.File, loc.Line, loc.Col))
	}
	return strings.Join(parts, ",")
}

func (l *inspectLocations) Set(text string) error {
	path, line, col, err := parseInspectLoc(text)
	if err != nil {
		return err
	}
	*l = append(*l, inspectLocation{File: path, Line: line, Col: col})
	return nil
}

type inspectResponse struct {
	Command   string          `json:"command"`
	Loc       inspectLocation `json:"loc"`
	Found     bool            `json:"found"`
	CompileOk bool            `json:"compile_ok"`
	Type      string          `json:"type,omitempty"`
	Doc       string          `json:"doc,omitempty"`
	Span      *inspectSpan    `json:"span,omitempty"`
	Symbol    *inspectSymbol  `json:"symbol,omitempty"`
}

func runInspect(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var locs inspectLocations
	fs.Var(&locs, "loc", "exact source position FILE:LINE:COL (1-based line/column); repeat for batch inspection")
	jsonOut := fs.Bool("json", false, "emit JSON (required in this vertical slice)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of inspect:

	gom inspect hover --loc FILE:LINE:COL --json
	gom inspect peek-def --loc FILE:LINE:COL --json
	gom inspect peek-def --loc FILE:LINE:COL --loc FILE:LINE:COL --json

Package-unit exact-position inspection with dependency interface definitions. Repeated --loc positions share one package-unit compile and produce one JSON object per input position. References, rename, and workspace search are not included.`)
		fs.PrintDefaults()
	}
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fs.Usage()
		return 0
	}
	if len(args) == 0 || (args[0] != "hover" && args[0] != "peek-def") {
		fs.Usage()
		return diag.ExitInternal
	}
	command := args[0]
	if err := fs.Parse(args[1:]); err != nil {
		return flagError(err)
	}
	if fs.NArg() != 0 || !*jsonOut {
		fs.Usage()
		return diag.ExitInternal
	}
	if len(locs) == 0 {
		fmt.Fprintln(stderr, "gom inspect: --loc is required")
		return diag.ExitInternal
	}
	target := locs[0]
	src, err := os.ReadFile(target.File)
	if err != nil {
		fmt.Fprintf(stderr, "gom inspect: read %s: %v\n", target.File, err)
		return diag.ExitInternal
	}
	in := input{path: filepath.Clean(target.File), src: src}
	inputs, err := readInspectUnit(in)
	if err != nil {
		fmt.Fprintf(stderr, "gom inspect: %v\n", err)
		return diag.ExitInternal
	}
	srcs := map[string][]byte{}
	inputByCanonical := map[string]string{}
	for _, unitIn := range inputs {
		srcs[unitIn.path] = unitIn.src
		inputByCanonical[canonicalInspectPath(unitIn.path)] = unitIn.path
	}
	offsets := make([]int, len(locs))
	hitFiles := make([]string, len(locs))
	targetContext := inspectModuleContextKey(target.File)
	for i, loc := range locs {
		inputPath, ok := inputByCanonical[canonicalInspectPath(loc.File)]
		if !ok || inspectModuleContextKey(loc.File) != targetContext {
			fmt.Fprintf(stderr, "gom inspect: %s is not in the package unit of %s\n", loc.File, target.File)
			return diag.ExitInternal
		}
		hitFiles[i] = inputPath
		off, err := inspectOffset(srcs[inputPath], loc.Line, loc.Col)
		if err != nil {
			fmt.Fprintf(stderr, "gom inspect: %s: %v\n", loc.File, err)
			return diag.ExitInternal
		}
		offsets[i] = off
	}
	results, gomi, err := compileInputs(inputs, true, nil, "", nil)
	if err != nil {
		fmt.Fprintf(stderr, "gom inspect: %v\n", err)
		return diag.ExitInternal
	}
	if len(results) == 0 || results[0].Typed == nil {
		fmt.Fprintln(stderr, "gom inspect: the input did not reach the typed AST")
		return diag.ExitInternal
	}
	lineIndexes := map[string]*diag.LineIndex{}
	inputIndex := map[string]int{}
	for i, unitIn := range inputs {
		lineIndexes[unitIn.path] = diag.NewLineIndex(unitIn.src)
		inputIndex[unitIn.path] = i
	}
	defResolver := newDiskFallbackResolver(diag.NewMapResolver(srcs), gomi)
	implJumpCache := map[string][]*syntax.File{}
	compileOK := true
	for _, r := range results {
		if r != nil && r.Diagnostics.HasError() {
			compileOK = false
			break
		}
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	allFound := true
	for i, loc := range locs {
		hitFile := hitFiles[i]
		result := results[inputIndex[hitFile]]
		var hit check.Expr
		var resolved *resolve.Resolved
		var typed *check.File
		if result != nil {
			resolved = result.Resolved
			typed = result.Typed
			if typed != nil {
				hit = findInspectHit(typed, hitFile, offsets[i])
			}
		}
		for _, overlay := range []check.Expr{
			findInspectTypeHit(resolved, hitFile, offsets[i]),
			findInspectDeclarationHit(resolved, typed, hitFile, offsets[i]),
		} {
			// Type and declaration-name occurrences carry no typed
			// expression node of their own. When the position lands on
			// such an identifier, any expression hit covering it is an
			// incidental enclosing node, so the strictly smaller overlay
			// hit wins.
			if overlay != nil && (hit == nil || overlay.Span().Len() < hit.Span().Len()) {
				hit = overlay
			}
		}
		resp := buildInspectResponse(command, compileOK, loc, hitFile, hit, lineIndexes, defResolver, implJumpCache)
		if err := enc.Encode(resp); err != nil {
			fmt.Fprintf(stderr, "gom inspect: %v\n", err)
			return diag.ExitInternal
		}
		if !resp.Found || (command == "peek-def" && (resp.Symbol == nil || resp.Symbol.Definition == nil)) {
			allFound = false
		}
	}
	if !allFound {
		return 1
	}
	return 0
}

func buildInspectResponse(command string, compileOK bool, loc inspectLocation, hitFile string, hit check.Expr, lineIndexes map[string]*diag.LineIndex, defResolver diag.Resolver, implJumpCache map[string][]*syntax.File) inspectResponse {
	resp := inspectResponse{Command: command, Loc: loc, CompileOk: compileOK}
	if hit == nil {
		return resp
	}
	resp.Found = true
	sp := inspectSpanOf(lineIndexes[hitFile], loc.File, hit.Span())
	resp.Span = &sp
	if sym := inspectSymbolOf(hit); sym != nil && sym.Kind == resolve.KindModule {
		// A module qualifier has no meaningful type — omit it rather
		// than printing a dangling type variable like `?a`.
	} else if hit.Type() == nil {
		if sym := inspectSymbolOf(hit); sym != nil {
			resp.Type = inspectTypeSymbolString(sym)
		}
	} else {
		resp.Type = inspectTypeString(hit.Type())
	}
	if sym := inspectSymbolOf(hit); sym != nil {
		is := inspectSymbol{Name: sym.Name, Kind: sym.Kind.String()}
		if sym.Def != nil {
			jumped := false
			if jt, ok := jumpToImplementation(sym, implJumpCache); ok {
				if li, err := defResolver.LineIndex(jt.file); err == nil {
					ds := inspectSpanOf(li, jt.file, jt.sp)
					is.Definition = &ds
					jumped = true
				}
				resp.Doc = jt.doc
			}
			if !jumped {
				if ds, ok := inspectDefSpan(defResolver, sym.Def); ok {
					is.Definition = ds
				}
			}
			if resp.Doc == "" {
				resp.Doc = inspectDoc(sym.Def)
			}
		}
		if resp.Doc == "" {
			resp.Doc = inspectBuiltinTypeDoc(sym)
		}
		resp.Symbol = &is
	}
	return resp
}

func parseInspectLoc(s string) (string, int, int, error) {
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return "", 0, 0, fmt.Errorf("invalid --loc %q (want FILE:LINE:COL)", s)
	}
	col, err := strconv.Atoi(s[i+1:])
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid --loc column: %w", err)
	}
	s = s[:i]
	j := strings.LastIndex(s, ":")
	if j < 0 {
		return "", 0, 0, fmt.Errorf("invalid --loc %q (want FILE:LINE:COL)", s)
	}
	line, err := strconv.Atoi(s[j+1:])
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid --loc line: %w", err)
	}
	path := s[:j]
	if path == "" || line < 1 || col < 1 {
		return "", 0, 0, fmt.Errorf("invalid --loc %q (line and column are 1-based)", s)
	}
	return path, line, col, nil
}

func inspectOffset(src []byte, line, col int) (int, error) {
	curLine, curCol := 1, 1
	for off, r := range string(src) {
		if curLine == line && curCol == col {
			return off, nil
		}
		if r == '\n' {
			curLine++
			curCol = 1
		} else {
			curCol++
		}
	}
	if curLine == line && curCol == col {
		return len(src), nil
	}
	return 0, fmt.Errorf("position %d:%d is outside the file", line, col)
}

func findInspectHit(f *check.File, path string, off int) check.Expr {
	var best check.Expr
	consider := func(e check.Expr) {
		if e == nil {
			return
		}
		sp := e.Span()
		if sp.File != path || !sp.Contains(off) {
			return
		}
		if best == nil || sp.Len() < best.Span().Len() {
			best = e
		}
	}
	considerPat := func(p check.Pat) {
		walkInspectPat(p, func(sym *resolve.Symbol, sp diag.Span, typ types.Type) {
			consider(&check.Var{Base: check.Base{Sp: sp, Typ: typ}, Sym: sym})
		})
	}
	scanExprs := func(e check.Expr) {
		check.WalkExpr(e, func(x check.Expr) {
			switch x := x.(type) {
			case *check.Lambda:
				for _, p := range x.Params {
					considerPat(p.Pat)
				}
			case *check.Let:
				considerPat(x.Pat)
			case *check.Match:
				for _, a := range x.Arms {
					considerPat(a.Pat)
				}
			case *check.For:
				considerPat(x.Pat)
			case *check.SelectExpr:
				for _, a := range x.Arms {
					if ra, ok := a.(*check.RecvArm); ok {
						considerPat(ra.Bind)
					}
				}
			case *check.RecordLit:
				// The literal itself binds no names, but each written
				// field name is a field occurrence: the smallest hit
				// at that position is the field, not the literal.
				// Punned fields carry no field-name occurrence —
				// their position is the variable reference (NameSp
				// stays zero).
				for _, fld := range x.Fields {
					if fld.Sym != nil && fld.NameSp.Valid() {
						consider(&check.Var{Base: check.Base{Sp: fld.NameSp, Typ: fld.Value.Type()}, Sym: fld.Sym})
					}
				}
			case *check.Lit, *check.Var, *check.Apply, *check.Hole, *check.MemberExpr,
				*check.FieldAssign, *check.Unary, *check.Binary, *check.StrInterp,
				*check.If, *check.Block, *check.Ignore, *check.Try, *check.GoExpr,
				*check.ListLit, *check.Spread, *check.TupleLit,
				*check.Ascribe:
				// These nodes bind no names.
			default:
				panic("unreachable")
			}
		})
	}
	for _, d := range f.Decls {
		check.WalkDecl(d, consider)
		switch d := d.(type) {
		case *check.FnDecl:
			if sd, ok := d.Sym.Def.(*syntax.FnDecl); ok && sd.Name != nil {
				consider(&check.Var{Base: check.Base{Sp: sd.Name.Sp, Typ: d.Sig}, Sym: d.Sym})
			}
			for _, p := range d.Params {
				considerPat(p.Pat)
			}
			scanExprs(d.Body)
		case *check.LetDecl:
			considerPat(d.Pat)
			scanExprs(d.Value)
		case *check.TestDecl:
			scanExprs(d.Body)
		case *check.TypeDecl:
			// Type declarations carry no value-level binders.
		default:
			panic("unreachable")
		}
	}
	return best
}

func walkInspectPat(p check.Pat, fn func(*resolve.Symbol, diag.Span, types.Type)) {
	if p == nil {
		return
	}
	bind := func(sym *resolve.Symbol, fallback diag.Span, typ types.Type) {
		if sym == nil {
			return
		}
		sp := fallback
		if sym.Def != nil && sym.Def.Span().Valid() {
			sp = sym.Def.Span()
		}
		fn(sym, sp, typ)
	}
	switch p := p.(type) {
	case *check.VarPat:
		bind(p.Sym, p.Span(), p.Type())
	case *check.TypePat:
		bind(p.Sym, p.Span(), p.Type())
	case *check.AsPat:
		bind(p.Sym, p.Span(), p.Type())
		walkInspectPat(p.Pat, fn)
	case *check.CtorPat:
		if p.Ctor != nil && p.Name != nil {
			fn(p.Ctor, p.Name.Span(), p.Type())
		}
		for _, a := range p.Args {
			walkInspectPat(a.Pat, fn)
		}
		for _, f := range p.Fields {
			if f.Sym != nil && f.NameSp.Valid() {
				fn(f.Sym, f.NameSp, f.Pat.Type())
			}
			walkInspectPat(f.Pat, fn)
		}
	case *check.TuplePat:
		for _, el := range p.Elems {
			walkInspectPat(el, fn)
		}
	case *check.RecordPat:
		for _, f := range p.Fields {
			if f.Sym != nil && f.NameSp.Valid() {
				fn(f.Sym, f.NameSp, f.Pat.Type())
			}
			walkInspectPat(f.Pat, fn)
		}
	case *check.ListPat:
		for _, el := range p.Elems {
			walkInspectPat(el, fn)
		}
		walkInspectPat(p.Rest, fn)
	case *check.OrPat:
		for _, el := range p.Alts {
			walkInspectPat(el, fn)
		}
	case *check.WildPat, *check.LitPat:
	default:
		panic("unreachable")
	}
}

// findInspectDeclarationHit resolves type and constructor declaration
// names through resolve's Defs table. These binding occurrences have no
// typed expression node, but they are part of the same exact-position
// hit model: the declaration introduces the symbol a use would inspect.
func findInspectDeclarationHit(res *resolve.Resolved, typed *check.File, path string, off int) check.Expr {
	if res == nil {
		return nil
	}
	var best *syntax.Ident
	var bestSym *resolve.Symbol
	for id, sym := range res.Defs {
		if sym == nil || (sym.Kind != resolve.KindType && sym.Kind != resolve.KindCtor) {
			continue
		}
		sp := id.Span()
		if sp.File != path || !sp.Contains(off) {
			continue
		}
		if best == nil || sp.Len() < best.Span().Len() {
			best = id
			bestSym = sym
		}
	}
	if best == nil {
		return nil
	}
	return &check.Var{Base: check.Base{Sp: best.Span(), Typ: inspectDeclaredCtorType(typed, bestSym)}, Sym: bestSym}
}

// inspectDeclaredCtorType reconstructs a locally declared constructor's
// value signature from its typed owner declaration. Declaration-name
// hits come from resolve's syntax-side Defs table, so they do not carry
// the type that a constructor use would have had.
func inspectDeclaredCtorType(typed *check.File, sym *resolve.Symbol) types.Type {
	if typed == nil || sym == nil || sym.Kind != resolve.KindCtor {
		return nil
	}
	for _, decl := range typed.Decls {
		td, ok := decl.(*check.TypeDecl)
		if !ok {
			continue
		}
		body, ok := td.Body.(*check.SumType)
		if !ok {
			continue
		}
		for _, variant := range body.Variants {
			if variant.Sym != sym {
				continue
			}
			args := make([]types.Type, len(td.TypeParams))
			for i, v := range td.TypeParams {
				args[i] = v
			}
			parent := &types.Con{Qual: td.Sym.Package, Name: td.Sym.Name, Args: args}
			if len(variant.Fields) == 0 {
				return parent
			}
			params := make([]types.FuncParam, len(variant.Fields))
			for i, field := range variant.Fields {
				params[i] = types.FuncParam{Label: field.Label, Type: field.Type}
			}
			return types.Fn(parent, params...)
		}
	}
	return nil
}

// findInspectTypeHit is the resolved-syntax overlay for positions that
// carry no typed expression node: type annotations and other type-name
// occurrences. The typed checker keeps the binder/expression types but
// not every surface TypeExpr occurrence, so exact-position inspection
// falls back to resolve's Uses table. Unlike a reference index this is
// still a single-position hit — the smallest resolved type/typevar
// identifier containing the offset.
func findInspectTypeHit(res *resolve.Resolved, path string, off int) check.Expr {
	if res == nil {
		return nil
	}
	var best *syntax.Ident
	var bestSym *resolve.Symbol
	for id, sym := range res.Uses {
		if sym == nil || (sym.Kind != resolve.KindType && sym.Kind != resolve.KindTypeVar) {
			continue
		}
		sp := id.Span()
		if sp.File != path || !sp.Contains(off) {
			continue
		}
		if best == nil || sp.Len() < best.Span().Len() {
			best = id
			bestSym = sym
		}
	}
	if best == nil {
		return nil
	}
	return &check.Var{Base: check.Base{Sp: best.Span()}, Sym: bestSym}
}

func inspectTypeSymbolString(sym *resolve.Symbol) string {
	if sym.Package != "" {
		return sym.Package + "." + sym.Name
	}
	return sym.Name
}

// inspectBuiltinTypeDoc is the hover text for builtin types that have
// no declaration site. Option and Result do have compiler-owned prelude
// declarations, so they normally never reach this table; local shadowing
// is excluded by the nil-Def check. The compiler-owned Go namespace has
// qualified builtin types with no declaration site as well.
func inspectBuiltinTypeDoc(sym *resolve.Symbol) string {
	if sym == nil || sym.Kind != resolve.KindType || sym.Def != nil {
		return ""
	}
	if sym.Package == "Go" {
		return builtinGoTypeDocs[sym.Name]
	}
	if sym.Package != "" {
		return ""
	}
	return builtinTypeDocs[sym.Name]
}

var builtinTypeDocs = map[string]string{
	"Unit":     "Unit type; the only value is () (spec section 3.1).",
	"Bool":     "Boolean truth value (spec section 3.1).",
	"Int":      "64-bit signed integer (spec section 3.1).",
	"Int32":    "32-bit signed integer (spec section 3.1).",
	"Int64":    "64-bit signed integer with an explicit-width spelling (spec section 3.1).",
	"Uint":     "64-bit unsigned integer (spec section 3.1).",
	"Uint64":   "64-bit unsigned integer with an explicit-width spelling (spec section 3.1).",
	"Float":    "64-bit IEEE 754 floating-point number (spec section 3.1).",
	"Char":     "Unicode code point (spec section 3.1).",
	"Byte":     "Go byte (uint8), used for byte-oriented I/O (spec section 3.1).",
	"String":   "String type (spec section 3.1).",
	"GoError":  "Go error value (spec section 3.1).",
	"List":     "Immutable list (spec section 3.1).",
	"Ref":      "Mutable reference cell (spec section 3.1).",
	"Array":    "Mutable array (spec section 3.1).",
	"Ptr":      "Go pointer type *T (spec section 3.1).",
	"View":     "Read-only subview sharing immutable list backing (spec section 3.1).",
	"Chan":     "Bidirectional channel (spec section 3.1).",
	"RecvChan": "Receive-only channel (spec section 3.1).",
	"SendChan": "Send-only channel (spec section 3.1).",
	"Task":     "Awaitable goroutine result (spec section 3.1).",
	"Scope":    "Structured concurrency scope (spec section 3.1).",
}

var builtinGoTypeDocs = map[string]string{
	"Slice": "Go slice view; operations such as length/get/append are Go.Slice type members (spec section 8.3).",
	"Map":   "opaque Go map; keys are Go-comparable and operations are Go.Map type members (spec section 8.3).",
	"Any":   "Go any (interface{}); extraction uses Go.try_as rather than Go.conv (spec section 8.3).",
	"Func0": "raw Go function value; convert with Go.fn0/Go.func0 before Gom/Go application (spec section 8.8).",
	"Func1": "raw Go function value; convert with Go.fn1/Go.func1 before Gom/Go application (spec section 8.8).",
	"Func2": "raw Go function value; convert with Go.fn2/Go.func2 before Gom/Go application (spec section 8.8).",
	"Func3": "raw Go function value; convert with Go.fn3/Go.func3 before Gom/Go application (spec section 8.8).",
}

func inspectSymbolOf(e check.Expr) *resolve.Symbol {
	switch e := e.(type) {
	case *check.Var:
		return e.Sym
	case *check.MemberExpr:
		return e.Sym
	case *check.Lit, *check.Apply, *check.Hole, *check.FieldAssign, *check.Unary,
		*check.Binary, *check.StrInterp, *check.Lambda, *check.If, *check.Match,
		*check.Block, *check.Let, *check.Ignore, *check.Try, *check.GoExpr, *check.For,
		*check.SelectExpr, *check.ListLit, *check.Spread, *check.TupleLit,
		*check.RecordLit, *check.Ascribe:
		return nil
	default:
		panic("unreachable")
	}
}

func inspectSpanOf(li *diag.LineIndex, path string, sp diag.Span) inspectSpan {
	return inspectSpan{File: path, Start: inspectPosOf(li.Pos(sp.Start)), End: inspectPosOf(li.Pos(sp.End))}
}

func inspectPosOf(p diag.Pos) inspectPos {
	return inspectPos{Line: p.Line, Col: p.Col, Offset: p.Offset}
}

// inspectModuleContextKey is the module lookup context a file spelling
// would have if it were the batch target. Physical directory equality alone
// is insufficient for symlink aliases: the same directory reached through a
// different module/workspace or through module-external scratch mode resolves
// imports differently.
func inspectModuleContextKey(path string) string {
	dir := filepath.Dir(filepath.Clean(path))
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if _, modDir, ok := moduleOf(dir); ok {
		return "module:" + canonicalDir(modDir) + "|work:" + workFile(dir)
	}
	return "dir:" + filepath.Clean(dir)
}

// canonicalInspectPath is only a lookup key for deciding whether two
// command-line spellings name the same package-unit file. It resolves
// symlinks in the containing directory, but not in the file itself: a
// symlinked file can belong to a different package directory even when it
// shares bytes with the target. The directory is evaluated without first
// cleaning away `..`, since symlink expansion can change what `..` means.
// The input's original spelling stays in user-visible `loc` output and in
// the package compile itself.
func canonicalInspectPath(path string) string {
	if !filepath.IsAbs(path) {
		if cwd, err := os.Getwd(); err == nil {
			path = cwd + string(os.PathSeparator) + path
		}
	}
	dir, base := filepath.Split(path)
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		return filepath.Join(resolved, base)
	}
	return filepath.Join(filepath.Clean(dir), base)
}

func readInspectUnit(target input) ([]input, error) {
	inputs := []input{target}
	dir := filepath.Dir(target.path)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read package unit %s: %w", dir, err)
	}
	for _, ent := range ents {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".gom") {
			continue
		}
		p := filepath.Join(dir, name)
		if filepath.Clean(p) == target.path {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read package unit member %s: %w", p, err)
		}
		inputs = append(inputs, input{path: filepath.Clean(p), src: b})
	}
	return inputs, nil
}

func inspectDefSpan(resolver diag.Resolver, n syntax.Node) (*inspectSpan, bool) {
	sp := n.Span()
	if d, ok := n.(*syntax.FnDecl); ok && d.Name != nil {
		sp = d.Name.Sp
	}
	if f, ok := n.(*syntax.Field); ok {
		if f.Name != nil {
			sp = f.Name.Sp
		} else if f.Label != nil {
			sp = f.Label.Sp
		}
	}
	li, err := resolver.LineIndex(sp.File)
	if err != nil {
		return nil, false
	}
	out := inspectSpanOf(li, sp.File, sp)
	return &out, true
}

func inspectDoc(n syntax.Node) string {
	switch d := n.(type) {
	case *syntax.FnDecl:
		if d.Doc != nil {
			return strings.TrimSpace(d.Doc.Text)
		}
	case *syntax.LetDecl:
		if d.Doc != nil {
			return strings.TrimSpace(d.Doc.Text)
		}
	case *syntax.TypeDecl:
		if d.Doc != nil {
			return strings.TrimSpace(d.Doc.Text)
		}
	case *syntax.Variant:
		if d.Doc != nil {
			return strings.TrimSpace(d.Doc.Text)
		}
	}
	return ""
}

// implJumpTarget is a definition site inside a dependency package's
// .gom implementation: the file, the declaration name span, and the
// doc comment attached to the implementation declaration.
type implJumpTarget struct {
	file string
	sp   diag.Span
	doc  string
}

// jumpToImplementation resolves a dependency symbol whose definition
// currently points into a `.gomi` interface to the matching declaration
// in the dependency package's `.gom` implementation files. The `.gom`
// files of a package live beside its `.gomi`, so the lookup parses the
// direct siblings of the interface file; results are cached per
// directory in cache. It reports false when the definition is not in a
// `.gomi`, the package carries no parseable `.gom` implementation
// (hand-written Go stdlib packages, interface-only modules), or no
// declaration matches — callers fall back to the `.gomi` span.
func jumpToImplementation(sym *resolve.Symbol, cache map[string][]*syntax.File) (*implJumpTarget, bool) {
	if sym == nil || sym.Def == nil {
		return nil, false
	}
	gomiFile := sym.Def.Span().File
	if !strings.HasSuffix(gomiFile, ".gomi") {
		return nil, false
	}
	dir := filepath.Dir(gomiFile)
	files, ok := cache[dir]
	if !ok {
		if implPath, src, embedded := gomstd.EmbeddedImplementationForGomi(gomiFile); embedded {
			f, _ := syntax.Parse(src, implPath)
			if f != nil {
				files = []*syntax.File{f}
			}
		} else {
			files = parseImplGomFiles(dir)
		}
		cache[dir] = files
	}
	if sym.Kind == resolve.KindField {
		// A field belongs to its record type or variant. Prefer the
		// owner carried by the field symbol; ownerless symbols from
		// older/test-constructed tables keep the compatibility rule
		// that a name match must be unique across the whole package.
		// Ambiguity inside the selected owner still falls back to the
		// `.gomi` span rather than jumping to the wrong field.
		var hit *implJumpTarget
		for _, f := range files {
			if f == nil {
				continue
			}
			for _, d := range f.Decls {
				if t, ok := matchImplField(d, sym); ok {
					if hit != nil {
						return nil, false
					}
					hit = t
				}
			}
		}
		if hit != nil {
			return hit, true
		}
		return nil, false
	}
	for _, f := range files {
		if f == nil {
			continue
		}
		for _, d := range f.Decls {
			if t, ok := matchImplDecl(d, sym); ok {
				return t, true
			}
		}
	}
	return nil, false
}

// matchImplField reports the implementation jump target when d — a
// type declaration — carries exactly one matching field or named
// payload slot of sym. Record bodies and sum-variant payloads are both
// scanned; positional slots carry no name and never match. A payload
// slot carrying OwnerCtor is searched only in that variant: owner type
// alone cannot distinguish same-named slots of sibling variants.
func matchImplField(d syntax.Decl, sym *resolve.Symbol) (*implJumpTarget, bool) {
	td, ok := d.(*syntax.TypeDecl)
	if !ok {
		return nil, false
	}
	if sym.Owner != nil && (td.Name == nil || td.Name.Name != sym.Owner.Name) {
		return nil, false
	}
	var hit *implJumpTarget
	matches := 0
	match := func(f *syntax.Field) {
		if f.ParamName() != sym.Name {
			return
		}
		sp := f.Span()
		if f.Name != nil {
			sp = f.Name.Sp
		} else if f.Label != nil {
			sp = f.Label.Sp
		}
		doc := implDocOf(td.Doc)
		matches++
		if hit == nil {
			hit = &implJumpTarget{file: sp.File, sp: sp, doc: doc}
		}
	}
	switch body := td.Body.(type) {
	case *syntax.RecordBody:
		for i := range body.Fields {
			match(&body.Fields[i])
		}
	case *syntax.SumBody:
		for i := range body.Variants {
			v := &body.Variants[i]
			if sym.OwnerCtor != nil && (v.Name == nil || v.Name.Name != sym.OwnerCtor.Name) {
				continue
			}
			for j := range v.Params {
				match(&v.Params[j])
			}
		}
	case *syntax.AliasBody, *syntax.AbstractBody:
		// Aliases and abstract types declare no fields.
	}
	if matches != 1 {
		return nil, false
	}
	return hit, true
}

func parseImplGomFiles(dir string) []*syntax.File {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []*syntax.File
	for _, ent := range ents {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".gom") {
			continue
		}
		path := filepath.Join(dir, name)
		src, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		f, _ := syntax.Parse(src, path)
		if f != nil {
			out = append(out, f)
		}
	}
	return out
}

// matchImplDecl reports the implementation jump target when d declares
// sym. Constructor names are package-scope unique in Gom, so a name
// match inside any sum type of the package identifies the variant; the
// owner type is preferred when the symbol carries one.
func matchImplDecl(d syntax.Decl, sym *resolve.Symbol) (*implJumpTarget, bool) {
	switch sym.Kind {
	case resolve.KindFunc:
		if fd, ok := d.(*syntax.FnDecl); ok {
			if fd.Name == nil || fd.Name.Name != sym.Name {
				return nil, false
			}
			return &implJumpTarget{file: fd.Name.Sp.File, sp: fd.Name.Sp, doc: implDocOf(fd.Doc)}, true
		}
		ld, ok := d.(*syntax.LetDecl)
		if !ok {
			return nil, false
		}
		vp, ok := ld.Pat.(*syntax.VarPat)
		if !ok || vp.Name == nil || vp.Name.Name != sym.Name {
			return nil, false
		}
		return &implJumpTarget{file: vp.Name.Sp.File, sp: vp.Name.Sp, doc: implDocOf(ld.Doc)}, true
	case resolve.KindVar:
		ld, ok := d.(*syntax.LetDecl)
		if !ok {
			return nil, false
		}
		vp, ok := ld.Pat.(*syntax.VarPat)
		if !ok || vp.Name == nil || vp.Name.Name != sym.Name {
			return nil, false
		}
		return &implJumpTarget{file: vp.Name.Sp.File, sp: vp.Name.Sp, doc: implDocOf(ld.Doc)}, true
	case resolve.KindType:
		td, ok := d.(*syntax.TypeDecl)
		if !ok || td.Name == nil || td.Name.Name != sym.Name {
			return nil, false
		}
		return &implJumpTarget{file: td.Name.Sp.File, sp: td.Name.Sp, doc: implDocOf(td.Doc)}, true
	case resolve.KindCtor:
		td, ok := d.(*syntax.TypeDecl)
		if !ok {
			return nil, false
		}
		sb, ok := td.Body.(*syntax.SumBody)
		if !ok {
			return nil, false
		}
		ownerMatch := sym.Owner == nil || td.Name == nil || td.Name.Name == sym.Owner.Name
		for i := range sb.Variants {
			v := &sb.Variants[i]
			if v.Name == nil || v.Name.Name != sym.Name || !ownerMatch {
				continue
			}
			doc := implDocOf(v.Doc)
			if doc == "" {
				doc = implDocOf(td.Doc)
			}
			return &implJumpTarget{file: v.Name.Sp.File, sp: v.Name.Sp, doc: doc}, true
		}
		return nil, false
	case resolve.KindField, resolve.KindModule, resolve.KindTypeVar,
		resolve.KindMethod, resolve.KindBuiltin:
		return nil, false
	default:
		panic("unreachable")
	}
}

func implDocOf(c *syntax.Comment) string {
	if c == nil {
		return ""
	}
	return strings.TrimSpace(c.Text)
}

func inspectTypeString(t types.Type) string {
	names := map[*types.Meta]string{}
	next := 0
	return types.Display(t, func(m *types.Meta) string {
		if s, ok := names[m]; ok {
			return s
		}
		name := fmt.Sprintf("?%c", 'a'+next)
		next++
		names[m] = name
		return name
	})
}

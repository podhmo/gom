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

type inspectResponse struct {
	Command   string         `json:"command"`
	Found     bool           `json:"found"`
	CompileOk bool           `json:"compile_ok"`
	Type      string         `json:"type,omitempty"`
	Doc       string         `json:"doc,omitempty"`
	Span      *inspectSpan   `json:"span,omitempty"`
	Symbol    *inspectSymbol `json:"symbol,omitempty"`
}

func runInspect(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.SetOutput(stderr)
	loc := fs.String("loc", "", "exact source position FILE:LINE:COL (1-based line/column)")
	jsonOut := fs.Bool("json", false, "emit JSON (required in this vertical slice)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of inspect:

	gom inspect hover --loc FILE:LINE:COL --json
	gom inspect peek-def --loc FILE:LINE:COL --json

Package-unit exact-position inspection with dependency interface definitions. References, rename, and workspace search are not included.`)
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
	path, line, col, err := parseInspectLoc(*loc)
	if err != nil {
		fmt.Fprintf(stderr, "gom inspect: %v\n", err)
		return diag.ExitInternal
	}
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "gom inspect: read %s: %v\n", path, err)
		return diag.ExitInternal
	}
	off, err := inspectOffset(src, line, col)
	if err != nil {
		fmt.Fprintf(stderr, "gom inspect: %v\n", err)
		return diag.ExitInternal
	}
	in := input{path: filepath.Clean(path), src: src}
	inputs, err := readInspectUnit(in)
	if err != nil {
		fmt.Fprintf(stderr, "gom inspect: %v\n", err)
		return diag.ExitInternal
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
	srcs := map[string][]byte{}
	for _, unitIn := range inputs {
		lineIndexes[unitIn.path] = diag.NewLineIndex(unitIn.src)
		srcs[unitIn.path] = unitIn.src
	}
	defResolver := newDiskFallbackResolver(diag.NewMapResolver(srcs), gomi)
	hit := findInspectHit(results[0].Typed, in.path, off)
	compileOK := true
	for _, r := range results {
		if r != nil && r.Diagnostics.HasError() {
			compileOK = false
			break
		}
	}
	resp := inspectResponse{Command: command, CompileOk: compileOK}
	if hit != nil {
		resp.Found = true
		sp := inspectSpanOf(lineIndexes[in.path], in.path, hit.Span())
		resp.Span = &sp
		resp.Type = inspectTypeString(hit.Type())
		if sym := inspectSymbolOf(hit); sym != nil {
			is := inspectSymbol{Name: sym.Name, Kind: sym.Kind.String()}
			if sym.Def != nil {
				if ds, ok := inspectDefSpan(defResolver, sym.Def); ok {
					is.Definition = ds
				}
				resp.Doc = inspectDoc(sym.Def)
			}
			resp.Symbol = &is
		}
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(resp); err != nil {
		fmt.Fprintf(stderr, "gom inspect: %v\n", err)
		return diag.ExitInternal
	}
	if !resp.Found || (command == "peek-def" && (resp.Symbol == nil || resp.Symbol.Definition == nil)) {
		return 1
	}
	return 0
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
	return filepath.Clean(path), line, col, nil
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
			case *check.Lit, *check.Var, *check.Apply, *check.Hole, *check.MemberExpr,
				*check.FieldAssign, *check.Unary, *check.Binary, *check.StrInterp,
				*check.If, *check.Block, *check.Ignore, *check.Try, *check.GoExpr,
				*check.ListLit, *check.Spread, *check.TupleLit, *check.RecordLit,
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
		for _, a := range p.Args {
			walkInspectPat(a.Pat, fn)
		}
		for _, f := range p.Fields {
			walkInspectPat(f.Pat, fn)
		}
	case *check.TuplePat:
		for _, el := range p.Elems {
			walkInspectPat(el, fn)
		}
	case *check.RecordPat:
		for _, f := range p.Fields {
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
	}
	return ""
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

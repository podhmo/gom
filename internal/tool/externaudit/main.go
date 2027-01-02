package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/iface"
	"github.com/podhmo/gom/internal/syntax"
)

type target struct {
	Dir     string
	Name    string
	Index   int
	Backing string
}

type signal struct {
	Target target
	Kind   string
	Detail string
	File   string
	Line   int
}

type scanReport struct {
	Targets  []target
	Signals  []signal
	Problems []string
}

type registration struct {
	kind    string
	dir     string
	name    string
	index   int
	backing string
	signal  string
	detail  string
	reason  string
	line    int
}

func main() {
	registryPath := flag.String("registry", "scripts/extern-callback-audit.txt", "extern callback audit registry")
	root := flag.String("root", "stdlib", "directory containing Gom packages to scan")
	flag.Parse()

	rep, err := scan(*root)
	if err != nil {
		fatal(err)
	}
	regs, err := loadRegistry(*registryPath)
	if err != nil {
		fatal(err)
	}
	validation := validateRegistry(rep, regs, *registryPath)
	problems := validation.problems

	for _, tg := range rep.Targets {
		var parts []string
		for i, sig := range rep.Signals {
			if sig.Target != tg {
				continue
			}
			state := "unregistered"
			if _, ok := validation.allowed[i]; ok {
				state = "allowed"
			}
			part := sig.Kind
			if sig.Detail != "" {
				part += ":" + sig.Detail
			}
			part += "(" + state + ")"
			parts = append(parts, part)
		}
		if len(parts) == 0 {
			parts = append(parts, "none")
		}
		reason := validation.targetReasons[targetKey(tg.Dir, tg.Name, tg.Index)]
		fmt.Printf("%s\t%s\t%d\t%s\t%s\t%s\n", tg.Dir, tg.Name, tg.Index, tg.Backing, strings.Join(parts, ","), reason)
	}
	if len(problems) != 0 {
		fmt.Fprintln(os.Stderr, "extern callback audit registry is out of sync:")
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, "  "+p)
		}
		fmt.Fprintln(os.Stderr, "register reviewed signals in scripts/extern-callback-audit.txt, or remove stale entries")
		os.Exit(1)
	}
}

type registryValidation struct {
	problems      []string
	allowed       map[int]registration
	targetReasons map[string]string
}

func validateRegistry(rep scanReport, regs []registration, registryPath string) registryValidation {
	out := registryValidation{
		problems:      append([]string{}, rep.Problems...),
		allowed:       map[int]registration{},
		targetReasons: map[string]string{},
	}
	targets := map[string]target{}
	for _, tg := range rep.Targets {
		targets[targetKey(tg.Dir, tg.Name, tg.Index)] = tg
	}
	registeredTargets := map[string]registration{}
	allows := []registration{}
	for _, reg := range regs {
		key := targetKey(reg.dir, reg.name, reg.index)
		switch reg.kind {
		case "target":
			if _, dup := registeredTargets[key]; dup {
				out.problems = append(out.problems, fmt.Sprintf("%s: duplicate target registry entry", key))
			}
			registeredTargets[key] = reg
			out.targetReasons[key] = reg.reason
			tg, ok := targets[key]
			if !ok {
				out.problems = append(out.problems, fmt.Sprintf("%s/%s:%d: registered target is stale", reg.dir, reg.name, reg.index))
			} else if tg.Backing != reg.backing {
				out.problems = append(out.problems, fmt.Sprintf("%s/%s:%d: registry backing %q does not match scanner backing %q", reg.dir, reg.name, reg.index, reg.backing, tg.Backing))
			}
		case "allow":
			if reg.signal == "" || reg.detail == "" {
				out.problems = append(out.problems, fmt.Sprintf("%s:%d: malformed allow entry", registryPath, reg.line))
				continue
			}
			allows = append(allows, reg)
			if _, ok := targets[key]; !ok {
				out.problems = append(out.problems, fmt.Sprintf("%s/%s:%d: allow entry target is stale", reg.dir, reg.name, reg.index))
			}
		default:
			out.problems = append(out.problems, fmt.Sprintf("%s:%d: unknown registry kind %q", registryPath, reg.line, reg.kind))
		}
	}
	for key, tg := range targets {
		if _, ok := registeredTargets[key]; !ok {
			out.problems = append(out.problems, fmt.Sprintf("%s/%s:%d: unregistered noescape extern backing %s", tg.Dir, tg.Name, tg.Index, tg.Backing))
		}
	}

	for i, sig := range rep.Signals {
		key := targetKey(sig.Target.Dir, sig.Target.Name, sig.Target.Index)
		for _, reg := range allows {
			if targetKey(reg.dir, reg.name, reg.index) != key || reg.signal != sig.Kind {
				continue
			}
			if reg.detail != "*" && reg.detail != sig.Detail {
				continue
			}
			out.allowed[i] = reg
			break
		}
		if _, ok := out.allowed[i]; !ok {
			out.problems = append(out.problems, fmt.Sprintf("%s/%s:%d: unregistered %s signal in %s (%s:%d)", sig.Target.Dir, sig.Target.Name, sig.Target.Index, sig.Kind, sig.Target.Backing, sig.File, sig.Line))
		}
	}
	for _, reg := range allows {
		matched := false
		for _, sig := range rep.Signals {
			if targetKey(reg.dir, reg.name, reg.index) == targetKey(sig.Target.Dir, sig.Target.Name, sig.Target.Index) && reg.signal == sig.Kind && (reg.detail == "*" || reg.detail == sig.Detail) {
				matched = true
				break
			}
		}
		if !matched {
			out.problems = append(out.problems, fmt.Sprintf("%s/%s:%d: stale allow entry for %s %s", reg.dir, reg.name, reg.index, reg.signal, reg.detail))
		}
	}
	return out
}

func scan(root string) (scanReport, error) {
	root = filepath.Clean(root)
	files := map[string]*packageFiles{}
	err := filepath.WalkDir(root, func(path string, ent fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		base := ent.Name()
		if ent.IsDir() {
			if rel != "." && (base == "vendor" || base == "testdata" || strings.HasPrefix(base, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		dir := filepath.Dir(path)
		pf := files[dir]
		if pf == nil {
			pf = &packageFiles{}
			files[dir] = pf
		}
		switch {
		case strings.HasSuffix(base, ".gom") && !syntax.IsTestOnlyFile(base):
			pf.gom = append(pf.gom, path)
		case strings.HasSuffix(base, ".gomi"):
			pf.gomi = append(pf.gomi, path)
		case strings.HasSuffix(base, ".go") && !strings.HasSuffix(base, "_test.go"):
			match, err := build.Default.MatchFile(dir, base)
			if err != nil {
				return fmt.Errorf("match %s: %w", path, err)
			}
			if match {
				pf.goFiles = append(pf.goFiles, path)
			}
		}
		return nil
	})
	if err != nil {
		return scanReport{}, err
	}

	var dirs []string
	for dir := range files {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	var rep scanReport
	for _, dir := range dirs {
		part, err := scanPackageDir(root, dir, files[dir])
		if err != nil {
			return scanReport{}, err
		}
		rep.Targets = append(rep.Targets, part.Targets...)
		rep.Signals = append(rep.Signals, part.Signals...)
		rep.Problems = append(rep.Problems, part.Problems...)
	}
	sort.Slice(rep.Targets, func(i, j int) bool {
		if rep.Targets[i].Dir != rep.Targets[j].Dir {
			return rep.Targets[i].Dir < rep.Targets[j].Dir
		}
		if rep.Targets[i].Name != rep.Targets[j].Name {
			return rep.Targets[i].Name < rep.Targets[j].Name
		}
		return rep.Targets[i].Index < rep.Targets[j].Index
	})
	sort.Slice(rep.Signals, func(i, j int) bool {
		a, b := rep.Signals[i], rep.Signals[j]
		if a.Target != b.Target {
			return targetSortKey(a.Target) < targetSortKey(b.Target)
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Detail != b.Detail {
			return a.Detail < b.Detail
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	return rep, nil
}

type packageFiles struct {
	gom     []string
	gomi    []string
	goFiles []string
}

type backingDecl struct {
	decl *ast.FuncDecl
	file string
	fset *token.FileSet
}

type goPackage struct {
	funcs   map[string]backingDecl
	globals map[string]bool
}

func scanPackageDir(root, dir string, files *packageFiles) (scanReport, error) {
	var rep scanReport
	if len(files.gom) == 0 {
		return rep, nil
	}
	externs := map[string]bool{}
	for _, path := range files.gom {
		src, err := os.ReadFile(path)
		if err != nil {
			return rep, err
		}
		f, diags := syntax.Parse(src, path)
		if diags.HasError() {
			rep.Problems = append(rep.Problems, fmt.Sprintf("%s: .gom parse errors", displayDir(root, dir)))
			continue
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *syntax.FnDecl:
				if d.Extern && d.Name != nil {
					externs[d.Name.Name] = true
				}
			case *syntax.LetDecl, *syntax.TypeDecl, *syntax.ImportDecl, *syntax.TestDecl, *syntax.ExternDecl:
			default:
				panic("unreachable")
			}
		}
	}
	if len(externs) == 0 {
		return rep, nil
	}

	noescape := map[string][]int{}
	for _, path := range files.gomi {
		src, err := os.ReadFile(path)
		if err != nil {
			return rep, err
		}
		for name, idxs := range iface.ScanNoescape(src) {
			noescape[name] = append(noescape[name], idxs...)
		}
	}
	relDir := displayDir(root, dir)
	var targets []target
	for name := range externs {
		idxs := uniqueInts(noescape[name])
		for _, idx := range idxs {
			targets = append(targets, target{Dir: relDir, Name: name, Index: idx, Backing: core.ExportName(name)})
		}
	}
	if len(targets) == 0 {
		return rep, nil
	}
	rep.Targets = targets

	gp, problems, err := parseGoPackage(files.goFiles)
	if err != nil {
		return rep, err
	}
	rep.Problems = append(rep.Problems, problems...)
	for _, tg := range targets {
		backing, ok := gp.funcs[tg.Backing]
		if !ok {
			rep.Problems = append(rep.Problems, fmt.Sprintf("%s/%s:%d: backing function %s not found in current build context", tg.Dir, tg.Name, tg.Index, tg.Backing))
			continue
		}
		params := flattenedParamNames(backing.decl.Type.Params)
		if tg.Index >= len(params) {
			rep.Problems = append(rep.Problems, fmt.Sprintf("%s/%s:%d: backing function %s has no parameter index %d", tg.Dir, tg.Name, tg.Index, tg.Backing, tg.Index))
			continue
		}
		for _, raw := range analyzeCallback(backing, params[tg.Index], gp.globals) {
			rep.Signals = append(rep.Signals, signal{Target: tg, Kind: raw.kind, Detail: raw.detail, File: raw.file, Line: raw.line})
		}
	}
	return rep, nil
}

func parseGoPackage(paths []string) (goPackage, []string, error) {
	out := goPackage{funcs: map[string]backingDecl{}, globals: map[string]bool{}}
	var problems []string
	for _, path := range paths {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return out, nil, fmt.Errorf("parse %s: %w", path, err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for _, name := range vs.Names {
							out.globals[name.Name] = true
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv != nil {
					continue
				}
				if prev, dup := out.funcs[d.Name.Name]; dup {
					problems = append(problems, fmt.Sprintf("%s: duplicate backing function %s in %s and %s", filepath.Dir(path), d.Name.Name, prev.file, filepath.Base(path)))
					continue
				}
				out.funcs[d.Name.Name] = backingDecl{decl: d, file: filepath.Base(path), fset: fset}
			}
		}
	}
	return out, problems, nil
}

func flattenedParamNames(params *ast.FieldList) []string {
	if params == nil {
		return nil
	}
	var out []string
	for _, field := range params.List {
		if len(field.Names) == 0 {
			out = append(out, "")
			continue
		}
		for _, name := range field.Names {
			out = append(out, name.Name)
		}
	}
	return out
}

type rawSignal struct {
	kind   string
	detail string
	file   string
	line   int
}

type parentIndex struct {
	parents map[ast.Node]ast.Node
	nodes   []ast.Node
}

type parentBuilder struct {
	idx   *parentIndex
	stack []ast.Node
}

func (v *parentBuilder) Visit(n ast.Node) ast.Visitor {
	if n == nil {
		v.stack = v.stack[:len(v.stack)-1]
		return nil
	}
	if len(v.stack) != 0 {
		v.idx.parents[n] = v.stack[len(v.stack)-1]
	}
	v.idx.nodes = append(v.idx.nodes, n)
	v.stack = append(v.stack, n)
	return v
}

func buildParentIndex(root ast.Node) *parentIndex {
	idx := &parentIndex{parents: map[ast.Node]ast.Node{}}
	ast.Walk(&parentBuilder{idx: idx}, root)
	return idx
}

func analyzeCallback(backing backingDecl, callback string, globals map[string]bool) []rawSignal {
	if callback == "" {
		return []rawSignal{{kind: "callback-parameter-unnamed"}}
	}
	idx := buildParentIndex(backing.decl.Body)
	var out []rawSignal

	for _, node := range idx.nodes {
		lit, ok := node.(*ast.FuncLit)
		if !ok {
			continue
		}
		refs := callbackRefs(lit, callback)
		if len(refs) == 0 {
			continue
		}
		var inner *rawSignal
		for _, ref := range refs {
			if sig := classifyDirectUse(backing, idx, ref, globals); sig != nil {
				inner = sig
				break
			}
		}
		if inner != nil {
			out = append(out, *inner)
			continue
		}
		if sig := classifyClosureUse(backing, idx, lit, globals); sig != nil {
			out = append(out, *sig)
		}
	}

	for _, node := range idx.nodes {
		ident, ok := node.(*ast.Ident)
		if !ok || ident.Name != callback {
			continue
		}
		if ancestorOfType[*ast.FuncLit](ident, idx.parents) != nil {
			continue
		}
		if sig := classifyDirectUse(backing, idx, ident, globals); sig != nil {
			out = append(out, *sig)
		}
	}
	return dedupeSignals(out)
}

func callbackRefs(root ast.Node, callback string) []*ast.Ident {
	var out []*ast.Ident
	ast.Inspect(root, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && ident.Name == callback {
			out = append(out, ident)
		}
		return true
	})
	return out
}

func classifyClosureUse(backing backingDecl, idx *parentIndex, lit *ast.FuncLit, globals map[string]bool) *rawSignal {
	ctx := skipParenUp(lit, idx.parents)
	if call, ok := ctx.(*ast.CallExpr); ok {
		if call.Fun == lit || skipParenDown(call.Fun) == lit {
			if ancestorOfType[*ast.GoStmt](call, idx.parents) != nil {
				return makeSignal(backing, lit, "detached-goroutine", "")
			}
			return nil
		}
		return makeSignal(backing, lit, "closure-pass", exprString(call.Fun))
	}
	switch ctx := ctx.(type) {
	case *ast.ReturnStmt:
		return makeSignal(backing, lit, "capturing-closure-return", "")
	case *ast.SendStmt:
		return makeSignal(backing, lit, "channel-send", "")
	case *ast.GoStmt:
		return makeSignal(backing, lit, "detached-goroutine", "")
	case *ast.CompositeLit:
		if ancestorOfType[*ast.ReturnStmt](lit, idx.parents) != nil {
			return makeSignal(backing, lit, "returned-structure-storage", "")
		}
		return makeSignal(backing, lit, "structure-storage", "")
	case *ast.AssignStmt:
		if assignmentHitsGlobal(ctx, globals) {
			return makeSignal(backing, lit, "package-global-assignment", "")
		}
		return makeSignal(backing, lit, "closure-value-use", "")
	}
	return makeSignal(backing, lit, "closure-value-use", "")
}

func classifyDirectUse(backing backingDecl, idx *parentIndex, ident *ast.Ident, globals map[string]bool) *rawSignal {
	if ancestorOfType[*ast.GoStmt](ident, idx.parents) != nil {
		return makeSignal(backing, ident, "detached-goroutine", "")
	}
	if ancestorOfType[*ast.SendStmt](ident, idx.parents) != nil {
		return makeSignal(backing, ident, "channel-send", "")
	}
	if isDirectCallee(ident, idx.parents) {
		return nil
	}
	if call, detail := callArgContext(ident, idx.parents); call != nil {
		if detail == "append" {
			if ancestorOfType[*ast.ReturnStmt](ident, idx.parents) != nil {
				return makeSignal(backing, ident, "returned-structure-storage", "")
			}
			return makeSignal(backing, ident, "structure-storage", "")
		}
		return makeSignal(backing, ident, "callback-pass", detail)
	}
	if as := nearestAssign(ident, idx.parents); as != nil {
		if assignmentHitsGlobal(as, globals) {
			return makeSignal(backing, ident, "package-global-assignment", "")
		}
		if assignmentStoresContainer(as) {
			return makeSignal(backing, ident, "structure-storage", "")
		}
		return makeSignal(backing, ident, "callback-value-use", "")
	}
	if ancestorOfType[*ast.ReturnStmt](ident, idx.parents) != nil {
		if _, direct := idx.parents[ident].(*ast.ReturnStmt); direct {
			return makeSignal(backing, ident, "callback-return", "")
		}
		return makeSignal(backing, ident, "returned-structure-storage", "")
	}
	if ancestorOfType[*ast.CompositeLit](ident, idx.parents) != nil {
		return makeSignal(backing, ident, "structure-storage", "")
	}
	return makeSignal(backing, ident, "callback-value-use", "")
}

func isDirectCallee(ident *ast.Ident, parents map[ast.Node]ast.Node) bool {
	call, ok := parents[ident].(*ast.CallExpr)
	return ok && call.Fun == ident
}

func callArgContext(ident *ast.Ident, parents map[ast.Node]ast.Node) (*ast.CallExpr, string) {
	parent := parents[ident]
	if kv, ok := parent.(*ast.KeyValueExpr); ok {
		parent = parents[kv]
	}
	call, ok := parent.(*ast.CallExpr)
	if !ok || call.Fun == ident {
		return nil, ""
	}
	return call, exprString(call.Fun)
}

func nearestAssign(ident *ast.Ident, parents map[ast.Node]ast.Node) *ast.AssignStmt {
	for n := parents[ident]; n != nil; n = parents[n] {
		switch n := n.(type) {
		case *ast.AssignStmt:
			return n
		case *ast.FuncLit, *ast.FuncDecl:
			return nil
		}
	}
	return nil
}

func assignmentHitsGlobal(as *ast.AssignStmt, globals map[string]bool) bool {
	for _, lhs := range as.Lhs {
		if globals[rootIdent(lhs)] {
			return true
		}
	}
	return false
}

func assignmentStoresContainer(as *ast.AssignStmt) bool {
	for _, lhs := range as.Lhs {
		switch lhs.(type) {
		case *ast.IndexExpr, *ast.SelectorExpr, *ast.StarExpr:
			return true
		}
	}
	return false
}

func rootIdent(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return rootIdent(e.X)
	case *ast.IndexExpr:
		return rootIdent(e.X)
	case *ast.StarExpr:
		return rootIdent(e.X)
	case *ast.ParenExpr:
		return rootIdent(e.X)
	}
	return ""
}

func ancestorOfType[T ast.Node](node ast.Node, parents map[ast.Node]ast.Node) T {
	var zero T
	for n := parents[node]; n != nil; n = parents[n] {
		if typed, ok := n.(T); ok {
			return typed
		}
	}
	return zero
}

func skipParenUp(node ast.Node, parents map[ast.Node]ast.Node) ast.Node {
	ctx := parents[node]
	for {
		if paren, ok := ctx.(*ast.ParenExpr); ok {
			ctx = parents[paren]
			continue
		}
		return ctx
	}
}

func skipParenDown(expr ast.Expr) ast.Expr {
	for {
		if paren, ok := expr.(*ast.ParenExpr); ok {
			expr = paren.X
			continue
		}
		return expr
	}
}

func exprString(expr ast.Expr) string {
	var buf bytes.Buffer
	fset := token.NewFileSet()
	if err := printer.Fprint(&buf, fset, expr); err != nil {
		return "<expr>"
	}
	return strings.ReplaceAll(buf.String(), "\n", "")
}

func makeSignal(backing backingDecl, node ast.Node, kind, detail string) *rawSignal {
	line := 0
	if backing.fset != nil {
		line = backing.fset.Position(node.Pos()).Line
	}
	return &rawSignal{kind: kind, detail: detail, file: backing.file, line: line}
}

func dedupeSignals(in []rawSignal) []rawSignal {
	seen := map[string]bool{}
	var out []rawSignal
	for _, sig := range in {
		key := sig.kind + "\x00" + sig.detail
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, sig)
	}
	return out
}

func uniqueInts(in []int) []int {
	seen := map[int]bool{}
	var out []int
	for _, x := range in {
		if x < 0 || seen[x] {
			continue
		}
		seen[x] = true
		out = append(out, x)
	}
	sort.Ints(out)
	return out
}

func displayDir(root, dir string) string {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return filepath.ToSlash(dir)
	}
	if rel == "." {
		return filepath.ToSlash(root)
	}
	return filepath.ToSlash(filepath.Join(root, rel))
}

func targetKey(dir, name string, index int) string {
	return dir + "/" + name + ":" + strconv.Itoa(index)
}

func targetSortKey(tg target) string {
	return targetKey(tg.Dir, tg.Name, tg.Index)
}

func loadRegistry(path string) ([]registration, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []registration
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			return nil, fmt.Errorf("%s:%d: want target DIR NAME INDEX BACKING [reason] or allow DIR NAME INDEX SIGNAL DETAIL [reason]", path, lineNo)
		}
		idx, err := strconv.Atoi(fields[3])
		if err != nil || idx < 0 {
			return nil, fmt.Errorf("%s:%d: invalid parameter index %q", path, lineNo, fields[3])
		}
		reg := registration{kind: fields[0], dir: fields[1], name: fields[2], index: idx, line: lineNo}
		switch reg.kind {
		case "target":
			reg.backing = fields[4]
			reg.reason = strings.Join(fields[5:], " ")
		case "allow":
			if len(fields) < 6 {
				return nil, fmt.Errorf("%s:%d: want allow DIR NAME INDEX SIGNAL DETAIL [reason]", path, lineNo)
			}
			reg.signal = fields[4]
			reg.detail = fields[5]
			reg.reason = strings.Join(fields[6:], " ")
		}
		out = append(out, reg)
	}
	return out, sc.Err()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

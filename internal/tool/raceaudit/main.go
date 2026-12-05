package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type report struct {
	dir    string
	goStmt int
	send   int
	recv   int
	sync   int
}

type registration struct {
	kind   string
	dir    string
	reason string
}

func main() {
	registryPath := flag.String("registry", "scripts/race-targets.txt", "race target registry")
	root := flag.String("root", ".", "repository root")
	flag.Parse()

	reports, err := scan(*root)
	if err != nil {
		fatal(err)
	}
	regs, err := loadRegistry(*registryPath)
	if err != nil {
		fatal(err)
	}

	detected := map[string]*report{}
	for _, r := range reports {
		if r.goStmt+r.send+r.recv+r.sync != 0 {
			detected[r.dir] = r
		}
	}
	registered := map[string]registration{}
	var problems []string
	for _, reg := range regs {
		if reg.kind != "target" && reg.kind != "exempt" {
			problems = append(problems, fmt.Sprintf("%s: unknown registry kind %q", reg.dir, reg.kind))
		}
		if _, ok := registered[reg.dir]; ok {
			problems = append(problems, fmt.Sprintf("%s: duplicate registry entry", reg.dir))
		}
		registered[reg.dir] = reg
		if detected[reg.dir] == nil {
			problems = append(problems, fmt.Sprintf("%s: registered but no AST concurrency signal remains", reg.dir))
		}
	}
	var detectedDirs []string
	for dir := range detected {
		detectedDirs = append(detectedDirs, dir)
	}
	sort.Strings(detectedDirs)
	for _, dir := range detectedDirs {
		r := detected[dir]
		reg, ok := registered[dir]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: unregistered AST concurrency signal (go=%d send=%d recv=%d sync=%d)", dir, r.goStmt, r.send, r.recv, r.sync))
			continue
		}
		fmt.Printf("%s\t%s\tgo=%d send=%d recv=%d sync=%d\t%s\n", dir, reg.kind, r.goStmt, r.send, r.recv, r.sync, reg.reason)
	}
	if len(problems) != 0 {
		fmt.Fprintln(os.Stderr, "race target registry is out of sync:")
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, "  "+p)
		}
		fmt.Fprintln(os.Stderr, "register the package as target or exempt in scripts/race-targets.txt, or remove the stale entry")
		os.Exit(1)
	}
}

func scan(root string) (map[string]*report, error) {
	reports := map[string]*report{}
	err := filepath.WalkDir(root, func(path string, ent fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		base := ent.Name()
		if ent.IsDir() {
			if rel != "." && (base == "vendor" || base == "testdata" || base == "experiments" || base == "tree-sitter-gom" || strings.HasPrefix(base, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(base, ".go") || strings.HasSuffix(base, ".pb.go") {
			return nil
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		r := reports[dir]
		if r == nil {
			r = &report{dir: dir}
			reports[dir] = r
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parse %s: %w", rel, err)
		}
		for _, spec := range f.Imports {
			p, _ := strconv.Unquote(spec.Path.Value)
			if p == "sync" || strings.HasPrefix(p, "sync/") {
				r.sync++
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.GoStmt:
				r.goStmt++
			case *ast.SendStmt:
				r.send++
			case *ast.UnaryExpr:
				if n.Op == token.ARROW {
					r.recv++
				}
			}
			return true
		})
		return nil
	})
	return reports, err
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
		if len(fields) < 2 {
			return nil, fmt.Errorf("%s:%d: want KIND DIR [reason]", path, lineNo)
		}
		out = append(out, registration{kind: fields[0], dir: fields[1], reason: strings.Join(fields[2:], " ")})
	}
	return out, sc.Err()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

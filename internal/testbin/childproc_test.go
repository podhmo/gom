package testbin_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestChildProcessCommandDiscipline keeps Go test result cache safety
// mechanical: tests must not spawn Go/toolchain children through direct
// exec.Command calls or rediscovered per-suite runner helpers. Use
// testbin.GoCommand/testbin.Build so the child build's module inputs are
// read by the parent test process. The allowlists are for children that
// have no untracked module inputs at all.
func TestChildProcessCommandDiscipline(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	execAllowlist := map[string][]string{
		// Re-executes the current test binary as a fixture oracle; the test
		// binary itself is already a cache input.
		"internal/gomtest/golden_test.go": {"exec.Command(os.Args[0]"},
		// The export-data file is opened by the parent importer below, so the
		// compiled representation that can affect the test is already tracked.
		"internal/build/fuzz_test.go": {"exec.Command(gobin, \"list\", \"-export\""},
		// `go version` reads no package or module input.
		"cmd/gom/multifile_test.go": {"exec.Command(gobin, \"version\")"},
	}
	runnerAllowlist := map[string][]string{}

	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", ".devin", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, data, 0)
		if err != nil {
			t.Errorf("parse %s: %v", rel, err)
			return nil
		}
		lines := strings.Split(string(data), "\n")
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CallExpr:
				sel, ok := node.Fun.(*ast.SelectorExpr)
				if !ok || (sel.Sel.Name != "Command" && sel.Sel.Name != "CommandContext") {
					return true
				}
				pkg, ok := sel.X.(*ast.Ident)
				if !ok || pkg.Name != "exec" {
					return true
				}
				line := lines[fset.Position(node.Pos()).Line-1]
				allowed := false
				for _, fragment := range execAllowlist[rel] {
					if strings.Contains(line, fragment) {
						allowed = true
						break
					}
				}
				if !allowed {
					t.Errorf("%s:%d: direct exec.%s in test; use testbin.GoCommand/testbin.Build or add a justified allowlist entry: %s",
						rel, fset.Position(node.Pos()).Line, sel.Sel.Name, strings.TrimSpace(line))
				}
			case *ast.FuncDecl:
				if node.Type.Results == nil {
					return true
				}
				for _, result := range node.Type.Results.List {
					text := exprText(result.Type)
					if strings.Contains(text, "*exec.Cmd") {
						allowed := false
						for _, name := range runnerAllowlist[rel] {
							if name == node.Name.Name {
								allowed = true
								break
							}
						}
						if !allowed {
							t.Errorf("%s:%d: test-local command runner %s returns %s; use testbin.GoCommand/testbin.Build instead",
								rel, fset.Position(node.Pos()).Line, node.Name.Name, text)
						}
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func exprText(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		return "*" + exprText(expr.X)
	case *ast.SelectorExpr:
		return exprText(expr.X) + "." + expr.Sel.Name
	case *ast.Ident:
		return expr.Name
	default:
		return "<expr>"
	}
}

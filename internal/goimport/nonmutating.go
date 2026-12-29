package goimport

// Callee-side `//gom:slice-nonmutating` contracts. Export data does
// not carry comments, so the loader reads this one opt-in lint contract
// from the package source directory reported by `go list -export`.
// The directive is intentionally narrow: it says the named slice
// parameters are not mutated in place, which refines W0501 without
// introducing a general mutation contract.

import (
	"go/ast"
	gobuild "go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

const sliceNonmutatingDirective = "//gom:slice-nonmutating"

// scanSliceNonmutating scans package source dir for
// `//gom:slice-nonmutating <param>...` doc directives. The result is
// keyed by `Func` for package functions and `Recv.Method` for methods;
// each value is aligned with the function's flattened parameter list
// (the receiver is not a parameter).
func scanSliceNonmutating(dir string) map[string][]bool {
	if dir == "" {
		return nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out map[string][]bool
	for _, ent := range ents {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), sliceNonmutatingDirective) {
			continue
		}
		match, err := gobuild.Default.MatchFile(dir, name)
		if err != nil || !match {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, data, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Doc == nil {
				continue
			}
			want := sliceNonmutatingParams(fset, fn.Doc)
			if len(want) == 0 {
				continue
			}
			names := flattenedParamNames(fn.Type.Params)
			if len(names) == 0 {
				continue
			}
			marks := make([]bool, len(names))
			marked := false
			for _, p := range want {
				for i, name := range names {
					if name == p {
						marks[i] = true
						marked = true
					}
				}
			}
			if !marked {
				continue
			}
			key := fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				recv := receiverBaseName(fn.Recv.List[0].Type)
				if recv == "" {
					continue
				}
				key = recv + "." + key
			}
			if out == nil {
				out = map[string][]bool{}
			}
			if prev := out[key]; len(prev) == len(marks) {
				// Platform-specific files can repeat a declaration shape.
				// A contract in any selected source file marks the parameter;
				// unselected files are already filtered by MatchFile.
				for i := range marks {
					prev[i] = prev[i] || marks[i]
				}
			} else {
				out[key] = marks
			}
		}
	}
	return out
}

func sliceNonmutatingParams(fset *token.FileSet, doc *ast.CommentGroup) []string {
	var out []string
	for _, c := range doc.List {
		if fset.Position(c.Slash).Column != 1 || !strings.HasPrefix(c.Text, sliceNonmutatingDirective) {
			continue
		}
		rest := strings.TrimPrefix(c.Text, sliceNonmutatingDirective)
		if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
			continue
		}
		out = append(out, strings.Fields(rest)...)
	}
	return out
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
			if name.Name == "_" {
				out = append(out, "")
			} else {
				out = append(out, name.Name)
			}
		}
	}
	return out
}

func receiverBaseName(x ast.Expr) string {
	switch x := x.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return receiverBaseName(x.X)
	case *ast.IndexExpr:
		return receiverBaseName(x.X)
	case *ast.IndexListExpr:
		return receiverBaseName(x.X)
	case *ast.ParenExpr:
		return receiverBaseName(x.X)
	default:
		return ""
	}
}

package codegen

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/diag"
)

// File translates a validated Core IR file into Go source.
//
// The input must pass core.Validate — codegen makes no semantic
// decisions of its own, so a malformed IR produces an
// *InvalidFileError instead of best-effort output. src is the .gom
// source text the file's spans index into; it feeds the
// `//line file.gom:N` directives mapping generated statements back
// to the source.
//
// The output is the gofmt'd contents of two files: the package
// source and, when the file declares tests, its _test.go half
// (docs/design.md section 4.8).
func File(f *core.File, src []byte) (*Output, error) {
	return fileWithUnitADTOverlay(f, src, nil, false)
}

// FileWithUnitADTOverlay translates f like File, but replaces its
// production-side per-file ADT constructor overlay with the package-unit
// aggregate. Only the member for which owner is true emits that
// aggregate; other production members emit none. Test-only files and
// generated test halves keep their existing file-local overlay behavior.
func FileWithUnitADTOverlay(f *core.File, src []byte, overlay *UnitADTOverlay, owner bool) (*Output, error) {
	return fileWithUnitADTOverlay(f, src, overlay, owner)
}

func fileWithUnitADTOverlay(f *core.File, src []byte, overlay *UnitADTOverlay, owner bool) (*Output, error) {
	if f == nil {
		return nil, fmt.Errorf("codegen: nil file")
	}
	if vs := core.Validate(f); len(vs) > 0 {
		return nil, &InvalidFileError{Violations: vs}
	}

	li := diag.NewLineIndex(src)

	main := newGen(li)
	main.fileImports = f.Imports
	main.selfPath = f.SelfImportPath
	main.reportEmit = true
	main.indexDecls(f)

	test := newGen(li)
	test.fileImports = f.Imports
	test.selfPath = f.SelfImportPath
	test.indexDecls(f)
	for _, im := range f.Imports {
		if im.Blank {
			// `import go _ "path"` — nothing references it, so it
			// registers eagerly instead of through imp(). It stays
			// out of the alias table: the same path can also be
			// named-imported and referenced. In a `_test.gom` file
			// every declaration is test-only, so the blank import
			// belongs to the generated test file too.
			if f.TestOnlyFile {
				test.blankImports[im.Path] = true
			} else {
				main.blankImports[im.Path] = true
			}
		}
	}

	out := &Output{}
	hasTestHalf := false
	for _, d := range f.Decls {
		if td, ok := d.(*core.TestDecl); ok {
			hasTestHalf = true
			out.Tests = append(out.Tests, TestMapping{
				Name:   td.Name,
				Func:   test.testDecl(td),
				Sp:     td.Sp,
				NameSp: td.NameSp,
			})
			continue
		}
		if testOnlyDecl(d) {
			// Test-only code (an `@test` helper or any declaration
			// of a `_test.gom` file) renders into the test half and
			// never reaches production output.
			hasTestHalf = true
			test.decl(d)
			continue
		}
		main.decl(d)
	}
	// Generated structural comparators belong to the package source
	// even when only test code reaches for them — an unused func is
	// legal Go, and the two halves share the file's symbol table.
	for _, d := range f.EqDecls {
		if f.TestOnlyFile {
			test.eqDecl(d)
		} else {
			main.eqDecl(d)
		}
	}
	// Generated display functions split by reacher: production
	// `display` splices mint Prod decls into the main half, while
	// assert_eq-only decls stay in the test half so production
	// output stays free of them.
	for _, d := range f.ShowDecls {
		if d.Prod && !f.TestOnlyFile {
			main.showDecl(d)
		} else {
			test.showDecl(d)
		}
	}
	if f.TestOnlyFile {
		test.adtConstructorRegistrations(test.scanADTUses(f))
	} else if overlay != nil {
		if owner && overlay.scan != nil {
			main.adtConstructorRegistrations(overlay.scan)
		}
	} else {
		main.adtConstructorRegistrations(main.scanADTUses(f))
	}

	source, sm, err := render(f.Package, main)
	if err != nil {
		return nil, err
	}
	out.Source = source
	out.SourceMap = sm

	if hasTestHalf {
		ts, tsm, err := render(f.Package, test)
		if err != nil {
			return nil, err
		}
		out.TestSource = ts
		out.TestSourceMap = tsm
	}

	// The ledgers' collision warnings surface with the output:
	// the main half reports decl-side shapes, the test half its
	// test-name evictions. The listing joins both halves — the
	// test gen's copy of the decl records is skipped so each
	// name appears once.
	out.Diags = append(main.emitDiags, test.emitDiags...)
	for _, r := range main.emitLog {
		out.EmitNames = append(out.EmitNames, EmitName{
			Kind: r.kind.String(), GomName: r.gomName,
			Name: r.name, Base: r.base, Sp: r.sp,
		})
	}
	for _, r := range test.emitLog {
		if r.kind == emitTest {
			out.EmitNames = append(out.EmitNames, EmitName{
				Kind: r.kind.String(), GomName: r.gomName,
				Name: r.name, Base: r.base, Sp: r.sp,
			})
		}
	}
	return out, nil
}

// Output is the result of File.
type Output struct {
	// Source is the formatted contents of `<pkg>.go`.
	Source []byte
	// TestSource is the formatted contents of `<pkg>_test.go` —
	// nil when the Core file declares no tests.
	TestSource []byte
	// Tests maps every `func TestX(t *testing.T)` emitted into
	// TestSource back to its `test "Name" { ... }` declaration, in
	// declaration order — `gom test` translates `go test -json`
	// events through it (docs/design.md section 4.8).
	Tests []TestMapping

	// SourceMap is the generated-Go → .gom anchor table of Source —
	// the byte-offset counterpart of the file's `//line` directives
	// (docs/design.md section 2.2's correspondence table). The build
	// layer exposes it on build.Result so go build / go vet errors
	// and panic stacks can be restored to .gom positions, and the
	// future LSP can query generated positions (P4-5/P4-6).
	SourceMap *diag.SourceMap
	// TestSourceMap is SourceMap's counterpart for TestSource —
	// nil when the file declares no tests.
	TestSourceMap *diag.SourceMap

	// Diags carries the emitted-name collision diagnostics the
	// generation ledger reports (E0608/W0602). A verbatim
	// double-claim is an error — the decls are valid Gom, but the
	// generated package would not compile, so the build layer
	// withholds the output.
	Diags diag.List
	// EmitNames lists every package-scope identifier the output
	// emits, with the decl it answers for — the generated-name
	// listing `gom dump -phase=emit` prints (the Go ABI
	// decision's 生成名の一覧化).
	EmitNames []EmitName
}

// EmitName records one package-level identifier File emits.
type EmitName struct {
	// Kind is the decl class: "type", "variant", "marker",
	// "func", "var", "test", or "internal" (generated helpers
	// like gomEqN whose names carry no user contract).
	Kind string
	// GomName is the owning Gom declaration's name — the
	// variant member spell for variant structs
	// ("T.Some"), the test string for test funcs.
	GomName string
	// Name is the emitted Go identifier.
	Name string
	// Base is the name the naming rule predicts before a
	// collision suffix; it equals Name for verbatim claims
	// (types, variants) and unevicted decls.
	Base string
	// Sp is the owner decl's span — zero for sibling-file
	// members, whose definitions live outside this file.
	Sp diag.Span
}

// TestMapping identifies one generated Go test function.
type TestMapping struct {
	// Name is the test's name as written in `test "Name" { ... }`.
	Name string
	// Func is the emitted Go function name (e.g. "TestRectArea",
	// "TestRectArea2" after a collision).
	Func string
	// Sp is the whole test declaration's span.
	Sp diag.Span
	// NameSp is the name literal's span — the test's identifying
	// position.
	NameSp diag.Span
}

// testOnlyDecl reports whether d is an `@test`-marked declaration —
// a FuncDecl or VarDecl whose symbol resolve flagged TestOnly
// (spec section 11). Type declarations cannot be marked.
func testOnlyDecl(d core.Decl) bool {
	switch d := d.(type) {
	case *core.FuncDecl:
		return d.Sym != nil && d.Sym.TestOnly
	case *core.VarDecl:
		return d.Sym != nil && d.Sym.TestOnly
	case *core.TestDecl:
		return true
	case *core.TypeDecl:
		return d.Sym != nil && d.Sym.TestOnly
	default:
		panic("unreachable")
	}
}

// ParseFile parses Output.Source into a go/ast tree — a convenience
// for callers and tests that want the AST the bytes describe.
func (o *Output) ParseFile() (*ast.File, *token.FileSet, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "gen.go", o.Source, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}
	return f, fset, nil
}

// render assembles a file's final text: the generated-code marker,
// the package clause, the collected imports, and the emitted body —
// then gofmt's it via format.Source. The returned map is the
// file's `//line` anchor table (docs/design.md section 2.2).
func render(pkg string, g *gen) ([]byte, *diag.SourceMap, error) {
	if g.needBlankEmbed {
		if _, ok := g.imports["embed"]; !ok && !g.blankImports["embed"] {
			g.blankImports["embed"] = true
		}
	}
	var out bytes.Buffer
	out.WriteString("// Code generated by gom. DO NOT EDIT.\n\n")
	out.WriteString("package " + g.safeIdent(pkg) + "\n")
	if len(g.imports)+len(g.blankImports) > 0 {
		out.WriteString("\nimport (\n")
		paths := make([]string, 0, len(g.imports))
		for p := range g.imports {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		for _, p := range paths {
			// The bound name is always emitted as an explicit
			// alias: Go binds an unqualified import under the
			// imported package's own `package` clause, which may
			// differ from the path's last element (a `lib/`
			// directory declaring `package other`) — and the
			// generated references all spell the bound name.
			// `lib "example.com/m/lib"` keeps `lib.X` honest
			// regardless of the clause the importer never sees
			// (docs/decisions/2026-11-06-generated-import-bound-name-alias.md).
			fmt.Fprintf(&out, "\t%s %q\n", g.imports[p], p)
		}
		blanks := make([]string, 0, len(g.blankImports))
		for p := range g.blankImports {
			blanks = append(blanks, p)
		}
		sort.Strings(blanks)
		for _, p := range blanks {
			fmt.Fprintf(&out, "\t_ %q\n", p)
		}
		out.WriteString(")\n")
	}
	out.WriteByte('\n')
	out.Write(g.buf.Bytes())

	src, err := format.Source(out.Bytes())
	if err != nil {
		return nil, nil, fmt.Errorf("codegen: generated source does not gofmt: %w\n%s", err, out.String())
	}
	spliced, sm := spliceLines(src, g.marks)
	return spliced, sm, nil
}

// spliceLines replaces each `//gomsrc:idx:N:file` sentinel with the
// real `//line file:N` directive at column 1. A `//line` directive
// pins the following line's column and gofmt will not re-indent
// after one, so directives are emitted as ordinary comments,
// formatted, and only then rewritten. Each rewritten directive also
// yields one source-map anchor — the line it pins paired with the
// span marks[idx] recorded when the sentinel was emitted — so the
// exported map cannot disagree with the directives in the output.
func spliceLines(src []byte, marks []diag.Span) ([]byte, *diag.SourceMap) {
	const marker = "//gomsrc:"
	var out bytes.Buffer
	out.Grow(len(src))
	sm := &diag.SourceMap{}
	lineNo := 0
	for len(src) > 0 {
		lineNo++
		i := bytes.IndexByte(src, '\n')
		var line []byte
		if i < 0 {
			line, src = src, nil
		} else {
			line, src = src[:i], src[i+1:]
		}
		trimmed := bytes.TrimLeft(line, " \t")
		if bytes.HasPrefix(trimmed, []byte(marker)) {
			rest := trimmed[len(marker):]
			if j := bytes.IndexByte(rest, ':'); j >= 0 {
				idx, err := strconv.Atoi(string(rest[:j]))
				rest = rest[j+1:]
				k := bytes.IndexByte(rest, ':')
				// A malformed sentinel — out-of-range or negative
				// index, missing line or empty file field — is
				// passed through verbatim rather than trusted;
				// marks[-1] must never index.
				if err == nil && k >= 0 && k+1 < len(rest) && 0 <= idx && idx < len(marks) {
					out.WriteString("//line ")
					out.Write(rest[k+1:])
					out.WriteByte(':')
					out.Write(rest[:k])
					out.WriteByte('\n')
					sm.Anchors = append(sm.Anchors, diag.Anchor{
						Line: lineNo + 1,
						Span: marks[idx],
					})
					continue
				}
			}
		}
		out.Write(line)
		out.WriteByte('\n')
	}
	return out.Bytes(), sm
}

// InvalidFileError reports a Core IR file that failed validation —
// code generation requires the guarantees the validator checks, so
// this is a caller bug, not a user diagnostic.
type InvalidFileError struct {
	Violations []core.Violation
}

func (e *InvalidFileError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "codegen: core file failed validation (%d violation(s))", len(e.Violations))
	for _, v := range e.Violations {
		fmt.Fprintf(&b, "\n  %s", v)
	}
	return b.String()
}

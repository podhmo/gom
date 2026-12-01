package scanner

import (
	"fmt"
	"go/build"
	stdscanner "go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type oracleToken struct {
	pos token.Pos
	tok token.Token
	lit string
}

type oracleError struct {
	line    int
	column  int
	offset  int
	message string
}

type oracleResult struct {
	tokens   []oracleToken
	errors   []oracleError
	end      token.Pos
	position []token.Position
}

func scanStdlib(src string) []oracleToken {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	var sc stdscanner.Scanner
	sc.Init(file, []byte(src), nil, stdscanner.ScanComments)
	var out []oracleToken
	for {
		pos, tok, lit := sc.Scan()
		out = append(out, oracleToken{pos, tok, lit})
		if tok == token.EOF {
			return out
		}
	}
}

func scanGom(src string) []oracleToken {
	return scanGomFull(src).tokens
}

func scanStdlibFull(src string) oracleResult {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	var sc stdscanner.Scanner
	var errs []oracleError
	sc.Init(file, []byte(src), func(pos token.Position, msg string) {
		errs = append(errs, oracleError{line: pos.Line, column: pos.Column, offset: pos.Offset, message: msg})
	}, stdscanner.ScanComments)
	var out []oracleToken
	for {
		pos, tok, lit := sc.Scan()
		out = append(out, oracleToken{pos, tok, lit})
		if tok == token.EOF {
			break
		}
	}
	positions := make([]token.Position, len(out))
	for i, tok := range out {
		positions[i] = file.PositionFor(tok.pos, true)
	}
	return oracleResult{tokens: out, errors: errs, end: sc.End(), position: positions}
}

func scanGomFull(src string) oracleResult {
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	sc := InitScanner(file, src, ScanOptions{ScanComments: true})
	var out []oracleToken
	for {
		t := Scan(sc)
		out = append(out, oracleToken{t.Pos, t.Tok, t.Lit})
		if t.Tok == token.EOF {
			break
		}
		if len(out) > 100000 {
			start := len(out) - 12
			panic(fmt.Sprintf("scanner did not terminate; last tokens: %v", out[start:]))
		}
	}
	var errs []oracleError
	for _, e := range Errors(sc) {
		errs = append(errs, oracleError{line: e.Pos.Line, column: e.Pos.Column, offset: e.Pos.Offset, message: e.Message})
	}
	positions := make([]token.Position, len(out))
	for i, tok := range out {
		positions[i] = file.PositionFor(tok.pos, true)
	}
	return oracleResult{tokens: out, errors: errs, end: End(sc), position: positions}
}

func TestScannerOracleTokenSequences(t *testing.T) {
	cases := []string{
		"",
		"x",
		"package main\n",
		"package main\n\nfunc main() {}\n",
		"x := y + 42\n",
		"if x >= 10 { x++ } else { x-- }\n",
		"0 123 0x1f 0o77 0b101 1.25 1e3 0x1p-2 1i\n",
		"\"string\" 'a' `raw`\n",
		"// comment\nx\n",
		"/* comment */ x\n",
		"/* line1\nline2 */ x\n",
		"a += 1; b -= 2; c *= 3; d /= 4; e %= 5\n",
		"a && b || !c; x &^ y; z <- ch\n",
		"a << 2 >>= 1; b <= 2 >= 1 == 0 != 3\n",
		"αβ_ö := 1; 日本語\n",
		"... ~ x\n",
		"\"a\\n\\x41\\u3042\\U0001f600\" '\\n' '\\x41'\n",
		"`raw\r\ntext`\n",
		"// comment\r\nx\r\n",
		"/* a\r\nb\r\nc */ x\n",
		"1_000 0x_1f 1_2.3_4e+5 0b1010_1111\n",
		"0x1p2 0x1.8p-2 1.e2 1.2i\n",
		"//line foo.go:10\nx\n",
		"//line foo.go:10:7\nx\n",
		"/*line other.go:20*/ x\n",
		"//line :10\nx\n",
		"//line bad.go:x\nx\n",
		"//line bad.go:0\nx\n",
		"//line bad.go:10:x\nx\n",
		"//line bad.go:10:0\nx\n",
		"//line bad.go:1073741825\nx\n",
		"//line bad.go:10:1073741825\nx\n",
		"x /*line mid.go:20*/ y\n",
		"  //line indented.go:30\nx\n",
	}
	for i, src := range cases {
		t.Run(fmt.Sprintf("case%d", i), func(t *testing.T) {
			want := scanStdlibFull(src)
			got := scanGomFull(src)
			compareOracleResults(t, got, want)
		})
	}
}

func TestScannerOracleWithoutComments(t *testing.T) {
	src := "x // one\ny /* two\nlines */ z\n"
	fset1 := token.NewFileSet()
	file1 := fset1.AddFile("input.go", -1, len(src))
	var std stdscanner.Scanner
	std.Init(file1, []byte(src), nil, 0)
	fset2 := token.NewFileSet()
	file2 := fset2.AddFile("input.go", -1, len(src))
	gom := InitScanner(file2, src, ScanOptions{})
	for i := 0; ; i++ {
		pos1, tok1, lit1 := std.Scan()
		got := Scan(gom)
		if got.Pos != pos1 || got.Tok != tok1 || got.Lit != lit1 {
			t.Fatalf("token %d mismatch: got (%d,%v,%q), want (%d,%v,%q)", i, got.Pos, got.Tok, got.Lit, pos1, tok1, lit1)
		}
		if tok1 == token.EOF {
			break
		}
	}
}

func TestScannerOracleRealGoCorpus(t *testing.T) {
	goroot := build.Default.GOROOT
	if goroot == "" {
		t.Skip("GOROOT is unavailable")
	}
	for _, pkg := range []string{"go/ast", "go/parser", "go/scanner", "go/token"} {
		dir := filepath.Join(goroot, "src", filepath.FromSlash(pkg))
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			info, err := entry.Info()
			if err != nil || info.Size() > 100*1024 {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			src := string(data)
			t.Run(filepath.ToSlash(strings.TrimPrefix(path, goroot+string(filepath.Separator))), func(t *testing.T) {
				compareOracleResults(t, scanGomFull(src), scanStdlibFull(src))
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestScannerOracleErrors(t *testing.T) {
	cases := []string{
		"\x00",
		"\xff",
		"\xff\xfeabcd",
		"\xfe\xffabcd",
		"x \ufeff\n",
		"@\n",
		"“x”\n",
		"\"unterminated",
		"'unterminated",
		"'ab'",
		"`unterminated",
		"/* unterminated",
		"\"bad\\q\"",
		"\"bad\\x1\"",
		"'\\u110000'",
		"08\n",
		"0b102\n",
		"0o189\n",
		"1__2\n",
		"1_\n",
		"0x\n",
		"1e\n",
		"0x1.2\n",
		"0b1.2\n",
		"1e1000000000000000000000\n",
	}
	for i, src := range cases {
		t.Run(fmt.Sprintf("case%d", i), func(t *testing.T) {
			compareOracleResults(t, scanGomFull(src), scanStdlibFull(src))
		})
	}
}

func compareOracleResults(t *testing.T, got, want oracleResult) {
	t.Helper()
	if len(got.tokens) != len(want.tokens) {
		t.Fatalf("token count mismatch: got %d want %d\ngot:  %v\nwant: %v", len(got.tokens), len(want.tokens), got.tokens, want.tokens)
	}
	for i := range want.tokens {
		if got.tokens[i] != want.tokens[i] {
			t.Fatalf("token %d mismatch: got (%d,%v,%q), want (%d,%v,%q)", i, got.tokens[i].pos, got.tokens[i].tok, got.tokens[i].lit, want.tokens[i].pos, want.tokens[i].tok, want.tokens[i].lit)
		}
		if got.position[i] != want.position[i] {
			t.Fatalf("position %d mismatch: got %#v, want %#v", i, got.position[i], want.position[i])
		}
	}
	if got.end != want.end {
		t.Fatalf("end mismatch: got %d want %d", got.end, want.end)
	}
	if len(got.errors) != len(want.errors) {
		t.Fatalf("error count mismatch: got %d want %d\ngot:  %v\nwant: %v", len(got.errors), len(want.errors), got.errors, want.errors)
	}
	for i := range want.errors {
		if got.errors[i] != want.errors[i] {
			t.Fatalf("error %d mismatch: got %#v, want %#v", i, got.errors[i], want.errors[i])
		}
	}
}

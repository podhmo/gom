package scanner

import (
	"fmt"
	stdscanner "go/scanner"
	"go/token"
	"testing"
)

type oracleToken struct {
	pos token.Pos
	tok token.Token
	lit string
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
	fset := token.NewFileSet()
	file := fset.AddFile("input.go", -1, len(src))
	sc := InitScanner(file, src, ScanOptions{ScanComments: true})
	var out []oracleToken
	for {
		t := Scan(sc)
		out = append(out, oracleToken{t.Pos, t.Tok, t.Lit})
		if t.Tok == token.EOF {
			return out
		}
		if len(out) > 10000 {
			panic("scanner did not terminate")
		}
	}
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
	}
	for i, src := range cases {
		t.Run(fmt.Sprintf("case%d", i), func(t *testing.T) {
			want := scanStdlib(src)
			got := scanGom(src)
			if len(got) != len(want) {
				t.Fatalf("token count mismatch: got %d want %d\ngot:  %v\nwant: %v", len(got), len(want), got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("token %d mismatch: got (%d,%v,%q), want (%d,%v,%q)", i, got[i].pos, got[i].tok, got[i].lit, want[i].pos, want[i].tok, want[i].lit)
				}
			}
		})
	}
}

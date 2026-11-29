package diag_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/diag"
)

// textOf renders rep in the default (plain) text format, failing on error.
func textOf(t *testing.T, rep diag.Report, res diag.Resolver) string {
	t.Helper()
	var buf bytes.Buffer
	if err := rep.WriteText(&buf, res, diag.TextOptions{}); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	return buf.String()
}

// TestWriteTextSingleLine pins the layout of a diagnostic on one
// source line: header, arrow, gutter, source line, underline, trailer.
func TestWriteTextSingleLine(t *testing.T) {
	src := []byte("let x = 1 + \"a\"\n")
	start := strings.Index(string(src), "\"a\"")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0401", "type mismatch").At(diag.SpanIn("f.gom", start, start+3)),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0401]: type mismatch
  --> f.gom:1:13
   |
1  | let x = 1 + "a"
   |             ^^^
For more information about this error, run ` + "`" + `gom explain E0401` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextMultiLine covers a span crossing several lines: each
// covered line is shown with the part inside the span underlined, and
// the gutter widens with the line numbers.
func TestWriteTextMultiLine(t *testing.T) {
	src := []byte("fn f =\n  match e {\n    Num -> 1\n  }\n")
	start := strings.Index(string(src), "match")
	end := strings.Index(string(src), "}") + 1
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0301", "non-exhaustive match on `Expr`").
			At(diag.SpanIn("f.gom", start, end)).
			AddNote("arms with guards do not count toward exhaustiveness"),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0301]: non-exhaustive match on ` + "`Expr`" + `
  --> f.gom:2:3
   |
2  |   match e {
   |   ^^^^^^^^^
3  |     Num -> 1
   | ^^^^^^^^^^^^
4  |   }
   | ^^^
   |
   = note: arms with guards do not count toward exhaustiveness
For more information about this error, run ` + "`" + `gom explain E0301` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextDetails renders a generic human-facing detail group.
// E0301 uses it for the spec's counterexample block; the renderer does
// not interpret the diagnostic code or Data keys.
func TestWriteTextDetails(t *testing.T) {
	src := []byte("fn f =\n  match e {\n    Num -> 1\n  }\n")
	start := strings.Index(string(src), "match")
	end := strings.Index(string(src), "}") + 1
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0301", "non-exhaustive match on `Expr`").
			At(diag.SpanIn("f.gom", start, end)).
			Set("missing_patterns", []string{"Neg (Num _)", "Let _ _ _"}).
			AddDetail("patterns not covered", "Neg (Num _)", "Let _ _ _").
			AddNote("arms with guards do not count toward exhaustiveness"),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0301]: non-exhaustive match on ` + "`Expr`" + `
  --> f.gom:2:3
   |
2  |   match e {
   |   ^^^^^^^^^
3  |     Num -> 1
   | ^^^^^^^^^^^^
4  |   }
   | ^^^
   |
   |  patterns not covered:
   |    Neg (Num _)
   |    Let _ _ _
   = note: arms with guards do not count toward exhaustiveness
For more information about this error, run ` + "`" + `gom explain E0301` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextLabels renders a secondary source label as its own
// located snippet after the primary span.
func TestWriteTextLabels(t *testing.T) {
	src := []byte("package main\n\nlet x : Int = \"s\"\n")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0401", "type mismatch: expected Int, got String").
			At(diag.SpanIn("main.gom", 28, 31)).
			AddLabel(diag.SpanIn("main.gom", 22, 25), "expected type declared here"),
	}}
	res := diag.NewMapResolver(map[string][]byte{"main.gom": src})

	want := `error[E0401]: type mismatch: expected Int, got String
  --> main.gom:3:15
   |
3  | let x : Int = "s"
   |               ^^^
   |
   = label: expected type declared here
  --> main.gom:3:9
   |
3  | let x : Int = "s"
   |         ^^^
For more information about this error, run ` + "`" + `gom explain E0401` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextFreeTextSanitizesTerminalControls applies the source
// snippet policy to every human-facing free-text slot. Newlines in
// notes/fix titles become visible control pictures rather than forging
// diagnostic structure; tabs expand like snippet tabs.
func TestWriteTextFreeTextSanitizesTerminalControls(t *testing.T) {
	src := []byte("bad\n")
	bad := "a\x1b[2K\x7f\u0085\tb"
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "message "+bad).
			At(diag.SpanIn("f.gom", 0, 3)).
			AddLabel(diag.SpanIn("f.gom", 0, 3), "label "+bad).
			AddDetail("detail "+bad, "line "+bad).
			AddNote("note first\nforged note " + bad).
			AddFix(diag.Fix{Title: "fix first\nforged fix " + bad, Applicability: diag.ApplicabilityUnsafe}),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})
	got := textOf(t, rep, res)

	for _, want := range []string{
		"message a␛[2K␡�    b",
		"label a␛[2K␡�    b",
		"detail a␛[2K␡�    b:",
		"line a␛[2K␡�    b",
		"note first␊forged note a␛[2K␡�    b",
		"fix first␊forged fix a␛[2K␡�    b (unsafe)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	for _, r := range []rune{'\x1b', '\x7f', '\u0085', '\t'} {
		if strings.ContainsRune(got, r) {
			t.Errorf("output contains terminal control %U: %q", r, got)
		}
	}
	if strings.Contains(got, "forged note line") || strings.Contains(got, "forged fix line") {
		t.Errorf("newline forged a continuation line:\n%s", got)
	}
}

// TestWriteTextSnippetSanitizesTerminalControls keeps control runes in
// dependency or input source snippets from reaching the terminal. The
// control pictures are one displayed rune, so underline alignment is
// unchanged.
func TestWriteTextSnippetSanitizesTerminalControls(t *testing.T) {
	src := []byte("let x = 1 // \x1b[2K\x7f\n")
	start := strings.Index(string(src), "x")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "x").At(diag.SpanIn("f.gom", start, start+1)),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0001]: x
  --> f.gom:1:5
   |
1  | let x = 1 // ␛[2K␡
   |     ^
For more information about this error, run ` + "`" + `gom explain E0001` + "`" + `.

error: aborting due to previous error
`
	got := textOf(t, rep, res)
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if strings.ContainsRune(got, '\x1b') || strings.ContainsRune(got, '\x7f') {
		t.Errorf("output contains terminal control rune: %q", got)
	}
}

// TestWriteTextSnippetControlAlignment places control runes and a tab
// before the underlined rune: replacing them must not move the caret.
func TestWriteTextSnippetControlAlignment(t *testing.T) {
	src := []byte("let \x1b\u0085\tx = 1\n")
	start := strings.Index(string(src), "x")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "x").At(diag.SpanIn("f.gom", start, start+1)),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0001]: x
  --> f.gom:1:8
   |
1  | let ␛�    x = 1
   |           ^
For more information about this error, run ` + "`" + `gom explain E0001` + "`" + `.

error: aborting due to previous error
`
	got := textOf(t, rep, res)
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextWideGutter checks the layout when line numbers reach
// two digits: the structural marks shift one column with the gutter.
func TestWriteTextWideGutter(t *testing.T) {
	lines := make([]string, 11)
	for i := range lines {
		lines[i] = "x"
	}
	lines[10] = "bad x"
	src := []byte(strings.Join(lines, "\n") + "\n")
	start := strings.Index(string(src), "bad")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Warning("W0001", "suspicious").At(diag.SpanIn("f.gom", start, start+3)),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `warning[W0001]: suspicious
   --> f.gom:11:1
    |
11  | bad x
    | ^^^

warning: 1 warning emitted
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextPointSpan: a zero-width span underlines one caret at
// the position.
func TestWriteTextPointSpan(t *testing.T) {
	src := []byte("abcdef\n")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "here").At(diag.Point("f.gom", 2)),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0001]: here
  --> f.gom:1:3
   |
1  | abcdef
   |   ^
For more information about this error, run ` + "`" + `gom explain E0001` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextSpanEndAtLineStart: a span ending at a line break
// underlines through the end of its last content line without
// spilling onto the next line (the end offset is exclusive).
func TestWriteTextSpanEndAtLineStart(t *testing.T) {
	src := []byte("ab\ncd\nef\n")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "x").At(diag.SpanIn("f.gom", 3, 6)), // "cd\n"
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0001]: x
  --> f.gom:2:1
   |
2  | cd
   | ^^^
For more information about this error, run ` + "`" + `gom explain E0001` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextNonASCII: underlines follow code-point columns; the
// caret for あ sits under the rune, not its byte position.
func TestWriteTextNonASCII(t *testing.T) {
	src := []byte("let s = \"あいう\"\n")
	start := bytes.Index(src, []byte("あ"))
	end := bytes.Index(src, []byte("\"\n"))
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "x").At(diag.SpanIn("f.gom", start, end)),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0001]: x
  --> f.gom:1:10
   |
1  | let s = "あいう"
   |          ^^^
For more information about this error, run ` + "`" + `gom explain E0001` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextTab: tabs display as four spaces and the underline
// still lands under the marked rune.
func TestWriteTextTab(t *testing.T) {
	src := []byte("f\tx\n")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "x").At(diag.SpanIn("f.gom", 2, 3)),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0001]: x
  --> f.gom:1:3
   |
1  | f    x
   |      ^
For more information about this error, run ` + "`" + `gom explain E0001` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextPositionless: a diagnostic without a location renders
// header, notes and fixes but no arrow or snippet.
func TestWriteTextPositionless(t *testing.T) {
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0203", "cannot resolve import \"no/such/pkg\"").
			AddNote("the package was not found").
			AddFix(diag.Fix{Title: "check the import path", Applicability: diag.ApplicabilitySafe}),
	}}
	res := diag.NewMapResolver(nil)

	want := `error[E0203]: cannot resolve import "no/such/pkg"
   = note: the package was not found
   = help: check the import path
For more information about this error, run ` + "`" + `gom explain E0203` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextNotesAndFixes: newlines in notes render as visible control
// pictures rather than forged structure, and non-safe fixes show their applicability.
func TestWriteTextNotesAndFixes(t *testing.T) {
	src := []byte("x\n")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "x").
			At(diag.SpanIn("f.gom", 0, 1)).
			AddNote("first line\nsecond line").
			AddFix(diag.Fix{Title: "poke it", Applicability: diag.ApplicabilityUnsafe}).
			AddFix(diag.Fix{Title: "fill the hole", Applicability: diag.ApplicabilityPlaceholder}),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})

	want := `error[E0001]: x
  --> f.gom:1:1
   |
1  | x
   | ^
   |
   = note: first line␊second line
   = help: poke it (unsafe)
   = help: fill the hole (placeholder)
For more information about this error, run ` + "`" + `gom explain E0001` + "`" + `.

error: aborting due to previous error
`
	if got := textOf(t, rep, res); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestWriteTextTrailers pins the closing line for each report shape.
func TestWriteTextTrailers(t *testing.T) {
	for _, tt := range []struct {
		name  string
		diags []diag.Diagnostic
		want  string
	}{
		{"one error", []diag.Diagnostic{diag.Error("E0001", "x")},
			"error: aborting due to previous error\n"},
		{"two errors", []diag.Diagnostic{diag.Error("E0001", "x"), diag.Error("E0002", "y")},
			"error: aborting due to 2 previous errors\n"},
		{"error and warning", []diag.Diagnostic{diag.Error("E0001", "x"), diag.Warning("W0001", "w")},
			"error: aborting due to previous error; 1 warning emitted\n"},
		{"error and warnings", []diag.Diagnostic{diag.Error("E0001", "x"), diag.Warning("W0001", "w"), diag.Warning("W0002", "v")},
			"error: aborting due to previous error; 2 warnings emitted\n"},
		{"warnings only", []diag.Diagnostic{diag.Warning("W0001", "w"), diag.Warning("W0002", "v")},
			"warning: 2 warnings emitted\n"},
		{"one warning", []diag.Diagnostic{diag.Warning("W0001", "w")},
			"warning: 1 warning emitted\n"},
		{"clean", nil, "success\n"},
		{"note does not fail", []diag.Diagnostic{diag.Note("N0001", "n")}, "success\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rep := diag.Report{Diagnostics: tt.diags}
			got := textOf(t, rep, diag.NewMapResolver(nil))
			if !strings.HasSuffix(got, tt.want) {
				t.Errorf("trailer = %q, want suffix %q", got, tt.want)
			}
			// Exactly one trailing line: the text before it is the
			// diagnostics (or nothing when clean).
			head := strings.TrimSuffix(got, tt.want)
			if tt.name == "clean" {
				if head != "" {
					t.Errorf("clean report should emit only the trailer: %q", got)
				}
			} else if !strings.HasSuffix(head, "\n\n") {
				t.Errorf("a blank line should precede the trailer: %q", got)
			}
		})
	}
}

// TestWriteTextOrderingAndSeparation: diagnostics emit in List.Sort
// order separated by blank lines; the report order is untouched.
func TestWriteTextOrderingAndSeparation(t *testing.T) {
	src := []byte("ab\ncd\n")
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0002", "later").At(diag.SpanIn("f.gom", 3, 4)),
		diag.Error("E0001", "earlier").At(diag.SpanIn("f.gom", 0, 1)),
	}}
	got := textOf(t, rep, res)
	first := strings.Index(got, "error[E0001]")
	second := strings.Index(got, "error[E0002]")
	if first < 0 || second < 0 || first > second {
		t.Errorf("diagnostics out of order:\n%s", got)
	}
	between := got[first:second]
	if !strings.Contains(between, "\n\n") {
		t.Errorf("diagnostics should be separated by a blank line:\n%s", got)
	}
	if rep.Diagnostics[0].Code != "E0002" {
		t.Error("WriteText reordered the report's diagnostics")
	}
}

// TestWriteTextColor checks that Color emits ANSI styling on the
// header, marks and carets, and nothing when disabled (covered by the
// other tests' byte-exact output).
func TestWriteTextColor(t *testing.T) {
	src := []byte("x\n")
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "x").At(diag.SpanIn("f.gom", 0, 1)),
	}}
	res := diag.NewMapResolver(map[string][]byte{"f.gom": src})
	var buf bytes.Buffer
	if err := rep.WriteText(&buf, res, diag.TextOptions{Color: true}); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "\x1b[1m\x1b[31merror[E0001]\x1b[0m") {
		t.Errorf("header should be bold red: %q", got)
	}
	if !strings.Contains(got, "\x1b[31m^\x1b[0m") && !strings.Contains(got, "1m\x1b[31m^\x1b[0m") {
		t.Errorf("caret should be red: %q", got)
	}
	if strings.Contains(got, "error[E0001]:") {
		t.Errorf("severity word should be wrapped in ANSI: %q", got)
	}
}

// TestWriteTextEmpty emits just the success trailer.
func TestWriteTextEmpty(t *testing.T) {
	got := textOf(t, diag.Report{}, diag.NewMapResolver(nil))
	if got != "success\n" {
		t.Errorf("got %q, want \"success\\n\"", got)
	}
}

func TestWriteTextUnresolvableSpan(t *testing.T) {
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "x").At(diag.SpanIn("missing.gom", 0, 1)),
	}}
	var buf bytes.Buffer
	err := rep.WriteText(&buf, diag.NewMapResolver(nil), diag.TextOptions{})
	if err == nil {
		t.Fatal("want error")
	}
	if !strings.Contains(err.Error(), "missing.gom") {
		t.Errorf("error should name the file: %v", err)
	}
}

func TestWriteTextInvalidDiagnostic(t *testing.T) {
	rep := diag.Report{Diagnostics: []diag.Diagnostic{
		diag.Error("E0001", "multi\nline"),
	}}
	var buf bytes.Buffer
	if err := rep.WriteText(&buf, diag.NewMapResolver(nil), diag.TextOptions{}); err == nil {
		t.Error("invalid diagnostic should fail")
	}
}

func TestWriteTextWriteError(t *testing.T) {
	res := diag.NewMapResolver(nil)
	rep := diag.Report{Diagnostics: []diag.Diagnostic{diag.Error("E0001", "x")}}
	if err := rep.WriteText(&failingWriter{}, res, diag.TextOptions{}); err == nil {
		t.Error("writer failure should be returned")
	}
}

// TestWriteTextExplainHintDedup: the explain hint prints once per
// distinct error code — a repeated code keeps one line, two codes
// keep two (wave46 lane E).
func TestWriteTextExplainHintDedup(t *testing.T) {
	src := "let x = 1 + \"a\"\nlet y = 2 + \"b\"\nlet z = 3 + \"c\"\n"
	res := diag.NewMapResolver(map[string][]byte{"f.gom": []byte(src)})
	mk := func(off int) diag.Diagnostic {
		return diag.Error("E0401", "type mismatch").At(diag.SpanIn("f.gom", off, off+1))
	}
	mk2 := diag.Error("E0301", "non-exhaustive").At(diag.SpanIn("f.gom", 0, 1))
	rep := diag.Report{Diagnostics: []diag.Diagnostic{mk(10), mk(24), mk2}}
	got := textOf(t, rep, res)
	if n := strings.Count(got, "gom explain E0401"); n != 1 {
		t.Errorf("E0401 hints = %d, want 1:\n%s", n, got)
	}
	if n := strings.Count(got, "gom explain E0301"); n != 1 {
		t.Errorf("E0301 hints = %d, want 1:\n%s", n, got)
	}
}

package diag

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// TextOptions controls Report.WriteText, the human-readable
// counterpart of the JSON Lines format (docs/spec.md section 12).
type TextOptions struct {
	// Color enables ANSI styling: severity words and underline carets
	// take the severity's color, structural marks ("-->", "|", "=")
	// are blue, and headers are bold. The zero value renders plain
	// text. The writer is never inspected — the caller decides (TTY
	// detection, NO_COLOR, a --color flag).
	Color bool
}

// ANSI styling used when TextOptions.Color is set.
const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiBlue   = "\x1b[34m"
)

// markStyle colors the structural marks "-->", "|" and "=".
const markStyle = ansiBlue

// sevStyle is the header/caret style of a severity.
func sevStyle(s Severity) string {
	switch s {
	case SeverityError:
		return ansiBold + ansiRed
	case SeverityWarning:
		return ansiBold + ansiYellow
	default:
		return ansiBold + ansiBlue
	}
}

// WriteText renders the report in the human-readable format
// (docs/spec.md section 12, "--format text"; the spec's E0301 example
// in section 4 shows the shape):
//
//	error[E0301]: non-exhaustive match on `Expr`
//	  --> eval.gom:2:3
//	   |
//	 2 |   match s {
//	   |   ^^^^^^^
//	   = note: arms with guards do not count toward exhaustiveness
//
// The layout follows the spec example's offsets, which are rustc's
// with one extra column: the structural marks "|" and "=" sit in the
// gutter one column wide of the largest line number. Like rustc,
// diagnostics are separated by a blank line and the output ends with
// a one-line trailer ("aborting due to previous error", "N warnings
// emitted", or "success").
//
// Text is a lossy rendering of the same internal diagnostics: it shows
// the header, the primary span with its source snippet, secondary labels,
// details, notes, and fix titles. Structured Data is machine-facing detail
// and is not rendered generically; phases attach the human-facing view as
// Details when it belongs in text output.
//
// Diagnostics are emitted in List.Sort order on a copy of the list.
// Each diagnostic must pass Validate and located spans must resolve
// through res; the first failure stops the write and is returned —
// the driver reports such failures as internal errors (exit code 2).
func (r Report) WriteText(w io.Writer, res Resolver, opts TextOptions) error {
	tw := &textWriter{w: w, res: res, color: opts.Color}
	diags := r.orderedDiagnostics()
	for i := range diags {
		if err := diags[i].Validate(); err != nil {
			return fmt.Errorf("diag: cannot emit diagnostics[%d]: %w", i, err)
		}
		if i > 0 {
			tw.printf("\n")
		}
		if err := tw.diagnostic(diags[i]); err != nil {
			return fmt.Errorf("diag: cannot emit diagnostics[%d]: %w", i, err)
		}
	}
	// rustc's --explain trailer: the code table ships inside the
	// binary, but nothing else tells the user — one line per
	// distinct error code after the diagnostic blocks (wave46
	// lane E).
	seen := map[Code]bool{}
	for i := range diags {
		d := diags[i]
		if d.Severity != SeverityError || seen[d.Code] {
			continue
		}
		if _, ok := LookupCode(d.Code); !ok {
			continue
		}
		seen[d.Code] = true
		tw.printf("For more information about this error, run `gom explain %s`.\n", d.Code)
	}
	if len(diags) > 0 {
		tw.printf("\n")
	}
	for i := range r.Tests {
		if i > 0 {
			tw.printf("\n")
		}
		tw.test(r.Tests[i])
	}
	if len(r.Tests) > 0 {
		tw.printf("\n")
	}
	tw.trailer(r)
	return tw.err
}

// test renders one test result:
//
//	test "rect area": ok (0.00s)
//	test "fails": FAIL (0.00s)
//	  --> area.gom:33:7
//	    area.gom:33: gom: assertion failed:
//	          actual:   6
//	          expected: 7
//
// The output lines (assertion values, panic traces) keep go test's
// own layout — they already carry the .gom positions the generated
// //line directives set.
func (tw *textWriter) test(t TestResult) {
	tag, style := "ok", ansiBold+ansiGreen
	switch {
	case t.Skipped:
		tag, style = "SKIP", ansiBold+ansiYellow
	case !t.OK:
		tag, style = "FAIL", ansiBold+ansiRed
	}
	tw.printf("%s %s (%.2fs)\n",
		tw.paint(ansiBold, "test "+strconv.Quote(t.Name)), tw.paint(style, tag), t.Elapsed)
	if !t.OK && !t.Span.IsZero() {
		// The declaration position matters only on failure — a
		// passing test's span is noise next to its verdict.
		if li, err := resolveIndex(tw.res, t.Span.File); err == nil {
			start := li.Pos(t.Span.Start)
			tw.printf("  %s %s:%d:%d\n", tw.paint(markStyle, "-->"),
				t.Span.File, start.Line, start.Col)
		}
	}
	for line := range strings.SplitSeq(strings.TrimRight(t.Output, "\n"), "\n") {
		if line != "" {
			tw.printf("    %s\n", line)
		}
	}
}

// textWriter accumulates one text stream, keeping the first write
// error so rendering helpers need no error plumbing.
type textWriter struct {
	w     io.Writer
	res   Resolver
	color bool
	err   error
}

// paint wraps s in an ANSI style when color is enabled.
func (tw *textWriter) paint(style, s string) string {
	if !tw.color || s == "" {
		return s
	}
	return style + s + ansiReset
}

// printf writes a formatted line; after a write error it is a no-op.
func (tw *textWriter) printf(format string, args ...any) {
	if tw.err != nil {
		return
	}
	_, tw.err = fmt.Fprintf(tw.w, format, args...)
}

// diagnostic renders one diagnostic block.
func (tw *textWriter) diagnostic(d Diagnostic) error {
	tag := d.Severity.String() + "[" + string(d.Code) + "]"
	tw.printf("%s: %s\n", tw.paint(sevStyle(d.Severity), tag), tw.paint(ansiBold, sanitizeFreeText(d.Message)))

	// The gutter width is the digit count of the largest displayed
	// line number across the primary span and secondary labels;
	// positionless diagnostics render with width 1.
	gutter := 1
	spanLast := func(sp Span) (int, error) {
		li, err := resolveIndex(tw.res, sp.File)
		if err != nil {
			return 0, err
		}
		start := li.Pos(sp.Start)
		last := start.Line
		if sp.End > sp.Start {
			last = li.Pos(sp.End - 1).Line
		}
		return last, nil
	}
	if !d.Span.IsZero() {
		last, err := spanLast(d.Span)
		if err != nil {
			return fmt.Errorf("diag: diagnostic %s: cannot resolve %q: %w",
				d.Code, d.Span.File, err)
		}
		if w := digitWidth(last); w > gutter {
			gutter = w
		}
	}
	for _, l := range d.Labels {
		last, err := spanLast(l.Span)
		if err != nil {
			return fmt.Errorf("diag: diagnostic %s: cannot resolve label %q in %q: %w",
				d.Code, l.Message, l.Span.File, err)
		}
		if w := digitWidth(last); w > gutter {
			gutter = w
		}
	}

	shown := false
	if !d.Span.IsZero() {
		if err := tw.spanSnippet(d.Span, gutter, sevStyle(d.Severity)); err != nil {
			return fmt.Errorf("diag: diagnostic %s: cannot resolve %q: %w",
				d.Code, d.Span.File, err)
		}
		shown = true
	}
	pad := strings.Repeat(" ", gutter+1)
	for _, l := range d.Labels {
		if shown {
			tw.printf("%s\n", tw.paint(markStyle, pad+" |"))
		}
		tw.labeled(pad, "label", l.Message)
		if err := tw.spanSnippet(l.Span, gutter, sevStyle(d.Severity)); err != nil {
			return fmt.Errorf("diag: diagnostic %s: cannot resolve label %q in %q: %w",
				d.Code, l.Message, l.Span.File, err)
		}
		shown = true
	}

	if shown && (len(d.Details) > 0 || len(d.Notes) > 0 || len(d.Fixes) > 0) {
		tw.printf("%s\n", tw.paint(markStyle, pad+" |"))
	}
	for _, dt := range d.Details {
		tw.printf("%s  %s:\n", tw.paint(markStyle, pad+" |"), sanitizeFreeText(dt.Label))
		for _, line := range dt.Lines {
			tw.printf("%s    %s\n", tw.paint(markStyle, pad+" |"), sanitizeFreeText(line))
		}
	}
	for _, n := range d.Notes {
		tw.labeled(pad, "note", n)
	}
	for _, f := range d.Fixes {
		suffix := ""
		switch f.Applicability {
		case ApplicabilityPlaceholder:
			suffix = " (placeholder)"
		case ApplicabilityUnsafe:
			suffix = " (unsafe)"
		}
		tw.labeled(pad, "help", f.Title+suffix)
	}
	return tw.err
}

// spanSnippet renders one source span with the text format's rustc-like
// location header and caret underline. The caller chooses gutter from
// the largest line number shown in the diagnostic so related snippets
// align.
func (tw *textWriter) spanSnippet(sp Span, gutter int, style string) error {
	li, err := resolveIndex(tw.res, sp.File)
	if err != nil {
		return err
	}
	start := li.Pos(sp.Start)
	first := start.Line
	// The span end is exclusive, so the last covered position is
	// the rune containing End-1: a span ending at a line break
	// underlines through it instead of spilling onto the next
	// line, and one ending mid-rune still covers the whole rune.
	last, endCol := first, start.Col+1
	if sp.End > sp.Start {
		lastByte := sp.End - 1
		last = li.Pos(lastByte).Line
		ls, _ := li.LineBounds(last)
		rel := lastByte - ls
		lastText := li.LineText(last)
		for rel > 0 && rel < len(lastText) && !utf8.RuneStart(lastText[rel]) {
			rel--
		}
		endCol = li.Pos(ls+rel).Col + 1
	}
	pad := strings.Repeat(" ", gutter+1)
	tw.printf("%s %s:%d:%d\n", tw.paint(markStyle, pad+"-->"),
		sp.File, start.Line, start.Col)
	tw.printf("%s\n", tw.paint(markStyle, pad+" |"))
	for line := first; line <= last; line++ {
		raw := string(li.LineText(line))
		text := expandTabs(sanitizeTerminalControls(raw))
		ucol, uend := 1, endCol
		if line == first {
			ucol = start.Col
		}
		if line < last {
			uend = utf8.RuneCountInString(raw) + 1
		}
		indent, carets := underlineCells(raw, ucol, uend)
		tw.printf("%*d  | %s\n", gutter, line, text)
		tw.printf("%s%s%s\n", tw.paint(markStyle, pad+" | "),
			strings.Repeat(" ", indent), tw.paint(style, strings.Repeat("^", carets)))
	}
	return tw.err
}

// labeled prints " = <label>: <text>" in the gutter. Free text is
// sanitized before rendering, so embedded newlines are visible control
// pictures rather than continuation lines.
func (tw *textWriter) labeled(pad, label, text string) {
	cont := strings.Repeat(" ", len(pad)+len(" = "+label+": "))
	for i, line := range strings.Split(sanitizeFreeText(text), "\n") {
		if i == 0 {
			tw.printf("%s%s%s\n", pad, tw.paint(markStyle, " = "+label+": "), line)
		} else {
			tw.printf("%s%s\n", cont, line)
		}
	}
}

// trailer prints the closing one-line summary rustc-style. Test
// failures rank between errors and warnings: a clean compile whose
// tests failed closes "error: M of N tests failed" rather than
// "success".
func (tw *textWriter) trailer(r Report) {
	errors, warnings := List(r.Diagnostics).Counts()
	run, failed, _ := r.testStats()
	switch {
	case errors > 0:
		var b strings.Builder
		if errors == 1 {
			b.WriteString("aborting due to previous error")
		} else {
			fmt.Fprintf(&b, "aborting due to %d previous errors", errors)
		}
		if warnings > 0 {
			fmt.Fprintf(&b, "; %d warning%s emitted", warnings, plural(warnings))
		}
		tw.printf("%s: %s\n", tw.paint(sevStyle(SeverityError), "error"), b.String())
	case failed > 0:
		var b strings.Builder
		fmt.Fprintf(&b, "%d of %d test%s failed", failed, run, plural(run))
		if warnings > 0 {
			fmt.Fprintf(&b, "; %d warning%s emitted", warnings, plural(warnings))
		}
		tw.printf("%s: %s\n", tw.paint(sevStyle(SeverityError), "error"), b.String())
	case warnings > 0:
		tw.printf("%s: %d warning%s emitted\n",
			tw.paint(sevStyle(SeverityWarning), "warning"), warnings, plural(warnings))
	default:
		tw.printf("%s\n", tw.paint(ansiBold+ansiGreen, "success"))
	}
}

// digitWidth returns the number of decimal digits of n (n >= 1).
func digitWidth(n int) int {
	w := 1
	for n >= 10 {
		n /= 10
		w++
	}
	return w
}

// plural returns "s" when n is not 1, for "N previous errors"-style
// phrasing.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// sanitizeTerminalControls replaces terminal-active control runes in
// a source snippet with one-cell visible runes. C0 controls use the
// Unicode control pictures (ESC becomes U+241B), DEL uses U+2421, and
// C1 controls become U+FFFD because they have no corresponding
// control-picture block. Tab is preserved for expandTabs. Keeping the
// replacement width at one rune preserves the column accounting shared
// with underlineCells.
func sanitizeTerminalControls(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return r
		case r < 0x20:
			return rune(0x2400 + r)
		case r == 0x7f:
			return '␡'
		case r >= 0x80 && r <= 0x9f:
			return '�'
		default:
			return r
		}
	}, s)
}

// sanitizeFreeText applies the source-snippet terminal-control policy
// to human-facing diagnostic text. Tabs expand to four spaces just as
// they do in snippets; newlines and other terminal-active controls become
// visible replacement runes, so note/fix text cannot forge diagnostic
// structure even though Validate deliberately preserves the internal text.
func sanitizeFreeText(s string) string {
	return expandTabs(sanitizeTerminalControls(s))
}

// expandTabs renders a source line for display: '\t' becomes four
// spaces, matching the cell width underlineCells assumes.
func expandTabs(s string) string {
	if !strings.ContainsRune(s, '\t') {
		return s
	}
	return strings.ReplaceAll(s, "\t", "    ")
}

// underlineCells computes the underline of the code-point column range
// [ucol, uend) on one line: the indent (display cells before the
// underline) and the caret count (display cells it covers). Every rune
// counts as one cell except '\t', which counts four to match
// expandTabs. Columns beyond the line's content — a span ending on
// the line's '\n', or past the end of an empty line — count one cell
// each; a zero-width range still emits one caret.
func underlineCells(text string, ucol, uend int) (indent, carets int) {
	col := 1
	for _, r := range text {
		if col >= uend {
			break
		}
		if col >= ucol {
			carets += runeCellWidth(r)
		} else {
			indent += runeCellWidth(r)
		}
		col++
	}
	for col < uend {
		carets++
		col++
	}
	if carets == 0 {
		carets = 1
	}
	return indent, carets
}

// runeCellWidth is the display width of one rune under the text
// format's column accounting: one cell per code point (the spec's
// column unit), four for '\t' to match the expanded display.
func runeCellWidth(r rune) int {
	if r == '\t' {
		return 4
	}
	return 1
}

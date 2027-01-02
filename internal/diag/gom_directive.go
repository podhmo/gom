package diag

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// GomDirective is one line comment whose text starts with `//gom:`.
// Head is the first whitespace-separated word after the prefix.
type GomDirective struct {
	Head string
	Text string
	Span Span
}

var knownGomDirectiveHeads = map[string]bool{
	"allow":             true,
	"embed":             true,
	"noescape":          true,
	"result-notaint":    true,
	"mutable":           true,
	"abstract":          true,
	"private":           true,
	"role-method":       true,
	"slice-nonmutating": true,
}

// KnownGomDirectiveHead reports whether head is in the toolchain's
// closed `//gom:` directive vocabulary, independent of whether the
// directive is meaningful at its position.
func KnownGomDirectiveHead(head string) bool {
	return knownGomDirectiveHeads[head]
}

// UnknownGomDirectiveHead reports whether head is neither known nor a
// glued spelling already covered by a known directive's malformed-use
// diagnostic path.
func UnknownGomDirectiveHead(head string) bool {
	return !knownGomDirectiveHeads[head] && !gluedKnownDirective(head)
}

// IsGomEmbedDirectiveText reports whether text — the comment body after
// the `//` marker, such as `gom:embed "x"` — starts the embed directive
// rather than a longer directive head. The empty and whitespace-separated
// forms are well-formed starts; a glued non-identifier continuation is
// still the embed directive so its malformed payload reaches E0512. An
// identifier-like continuation (`embedded`) is a different head and stays
// on the unknown-directive path.
func IsGomEmbedDirectiveText(text string) bool {
	rest, ok := strings.CutPrefix(text, "gom:embed")
	if !ok {
		return false
	}
	if rest == "" || rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\r' {
		return true
	}
	return gluedEmbedPayload(rest)
}

func gluedEmbedPayload(rest string) bool {
	if rest == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return r != '_' && r != '-' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

// ScanGomDirectives scans source text for `//gom:` line directives.
// Like ScanAllow it is lexical: directive-looking text inside block
// comments, strings, or non-line-leading comments is not a directive.
func ScanGomDirectives(src []byte, path string) []GomDirective {
	off := 0
	var lex allowLexState
	var out []GomDirective
	for _, line := range strings.Split(string(src), "\n") {
		start := off
		off += len(line) + 1
		trimmed, ok := lex.scan(line)
		if !ok || !strings.HasPrefix(trimmed, "//gom:") {
			continue
		}
		rest := strings.TrimPrefix(trimmed, "//gom:")
		head := rest
		if i := strings.IndexAny(head, " \t"); i >= 0 {
			head = head[:i]
		}
		out = append(out, GomDirective{
			Head: head,
			Text: trimmed,
			Span: Span{File: path, Start: start, End: start + len(line)},
		})
	}
	return out
}

// ScanUnknownGomDirectives reports W0004 for `//gom:` directive heads
// outside the closed vocabulary. Known heads are accepted regardless of
// whether their payload or placement is meaningful here; those are the
// individual directive implementations' diagnostics, not unknown-head
// diagnostics. Glued `allow`/`embed` payloads are left to their malformed
// directive paths rather than reported twice.
func ScanUnknownGomDirectives(src []byte, path string) List {
	var out List
	for _, gd := range ScanGomDirectives(src, path) {
		if !UnknownGomDirectiveHead(gd.Head) {
			continue
		}
		msg := fmt.Sprintf("unknown `//gom:` directive %q: the current toolchain does not recognize it; it may be a typo or require a newer gom toolchain", gd.Head)
		d := Warning("W0004", msg).
			At(gd.Span).
			Set("directive", gd.Head)
		if cands := directiveCandidates(gd.Head); len(cands) > 0 {
			d = d.Set("candidates", cands).AddNote("did you mean `//gom:" + cands[0] + "`?")
		}
		out.Add(d)
	}
	return out
}

func gluedKnownDirective(head string) bool {
	if rest, ok := strings.CutPrefix(head, "allow"); ok && gluedAllowCode(rest) {
		// ScanAllow diagnoses `allowE0301`-style glued code lists as malformed.
		// Hyphenated or lowercase extensions such as `allow-unused` are
		// unknown heads instead, so future metadata can carry forward.
		return true
	}
	if rest, ok := strings.CutPrefix(head, "embed"); ok {
		// `embed"x"` is a malformed embed payload. A glued identifier
		// continuation such as `embedded` is instead an unknown head.
		return gluedEmbedPayload(rest)
	}
	return false
}

func gluedAllowCode(rest string) bool {
	if len(rest) < 5 || (rest[0] != 'E' && rest[0] != 'W' && rest[0] != 'N') {
		return false
	}
	for i := 1; i < 5; i++ {
		if rest[i] < '0' || rest[i] > '9' {
			return false
		}
	}
	return true
}

func directiveCandidates(head string) []string {
	var out []string
	for name := range knownGomDirectiveHeads {
		if name == "abstract" || name == "private" {
			continue // retired heads are tombstones, not spellings to recommend
		}
		if osaDistance(head, name) == 1 {
			out = append(out, name)
		}
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}

// osaDistance is the optimal string alignment edit distance: insertion,
// deletion, substitution, and adjacent transposition each cost one.
func osaDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prevprev := make([]int, len(rb)+1)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			cur[j] = min3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				cur[j] = min(cur[j], prevprev[j-2]+1)
			}
		}
		copy(prevprev, prev)
		copy(prev, cur)
	}
	return prev[len(rb)]
}

func min3(a, b, c int) int {
	return min(min(a, b), c)
}

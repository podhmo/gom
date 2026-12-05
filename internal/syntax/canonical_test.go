package syntax

import (
	"bytes"
	"testing"

	"github.com/podhmo/gom/internal/diag"
)

func TestCanonicalLineLayoutIgnoresColumnsButNotLines(t *testing.T) {
	base := []byte("package main\n\nfn main () -> Int = 1\n")
	sameLine := []byte("package main\n\nfn main () -> Int =  1\n")
	if !bytes.Equal(CanonicalLineLayout(base, nil), CanonicalLineLayout(sameLine, nil)) {
		t.Fatal("column-only spacing changed the line layout")
	}
	shifted := []byte("package main\n\n// note\nfn main () -> Int = 1\n")
	if bytes.Equal(CanonicalLineLayout(base, nil), CanonicalLineLayout(shifted, nil)) {
		t.Fatal("line-shifting comment did not change the line layout")
	}
}

func TestCanonicalLineLayoutDropSpansStillTrackLaterTokens(t *testing.T) {
	base := []byte("package main\n\ntest \"x\" {\n  assert true\n}\n\nfn main () -> Int = 1\n")
	shifted := []byte("package main\n\ntest \"x\" {\n\n  assert true\n}\n\nfn main () -> Int = 1\n")
	drop := TestDeclSpans(base, "")
	if len(drop) == 0 {
		t.Fatal("no test decl span")
	}
	if bytes.Equal(CanonicalLineLayout(base, drop), CanonicalLineLayout(shifted, drop)) {
		t.Fatal("dropped test decl hid a line shift in later implementation tokens")
	}
}

func TestCanonicalLineLayoutTracksMultilineTokenEnd(t *testing.T) {
	base := []byte("package main\n\nlet s = `a`\n")
	multiline := []byte("package main\n\nlet s = `a\nb`\n")
	if bytes.Equal(CanonicalLineLayout(base, []diag.Span{}), CanonicalLineLayout(multiline, []diag.Span{})) {
		t.Fatal("multiline token end did not change the line layout")
	}
}

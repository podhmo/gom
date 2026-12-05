package syntax

import (
	"encoding/binary"

	"github.com/podhmo/gom/internal/diag"
)

// Canonical renders src's token stream — token kinds plus the
// literal text of spelling-bearing tokens — with comments, blank
// lines and positions stripped. Two sources differing only in
// trivia produce identical output, so a hash of Canonical(src) is
// the semantic normalized-source fingerprint the incremental build cache
// combines with the line-layout fingerprint (docs/design.md section 5). Tokens inside the spans of
// `drop` are omitted: the cache excludes `test` and `@test`
// declarations by passing their spans so a test-only edit does not
// invalidate a package's `gom build` outputs.
func Canonical(src []byte, drop []diag.Span) []byte {
	r := lex(src, "")
	var b []byte
tok:
	for _, t := range r.toks {
		for _, sp := range drop {
			if t.start >= sp.Start && t.end <= sp.End {
				continue tok
			}
		}
		b = append(b, byte(t.kind))
		switch t.kind {
		case tokIdent, tokUIdent, tokInt, tokFloat, tokChar, tokString, tokStrText:
			b = append(b, src[t.start:t.end]...)
			b = append(b, 0)
		}
	}
	return b
}

// CanonicalLineLayout renders the line positions of src's real token
// stream, using the same drop spans as Canonical. It intentionally
// ignores columns and byte offsets: generated Go artifacts pin source
// positions with line-granularity //line directives, so a formatting
// edit that does not move tokens across lines need not regenerate,
// while inserted comments or blank lines that do move them must.
func CanonicalLineLayout(src []byte, drop []diag.Span) []byte {
	r := lex(src, "")
	li := diag.NewLineIndex(src)
	var b []byte
tok:
	for _, t := range r.toks {
		if t.kind == tokEOF || t.kind == tokNewline || t.kind == tokNL {
			continue
		}
		for _, sp := range drop {
			if t.start >= sp.Start && t.end <= sp.End {
				continue tok
			}
		}
		end := t.end
		if end > t.start {
			end--
		}
		b = binary.AppendUvarint(b, uint64(li.Pos(t.start).Line))
		b = binary.AppendUvarint(b, uint64(li.Pos(end).Line))
	}
	return b
}

// TestDeclSpans returns the spans of src's `test` and `@test`
// declarations — the drop list Canonical's build-cache use wants.
// A file that does not parse still gets a canonical token stream;
// its decls just cannot be identified, so no spans are dropped.
func TestDeclSpans(src []byte, file string) []diag.Span {
	f, _ := Parse(src, file)
	if f == nil {
		return nil
	}
	var spans []diag.Span
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *FnDecl:
			if d.TestOnly {
				spans = append(spans, d.Sp)
			}
		case *LetDecl:
			if d.TestOnly {
				spans = append(spans, d.Sp)
			}
		case *TestDecl:
			spans = append(spans, d.Sp)
		case *TypeDecl, *ImportDecl, *ExternDecl:
		default:
			panic("unreachable")
		}
	}
	return spans
}

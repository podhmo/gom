package textkit

import "strings"

// normalize backs `fn normalize` in textkit.gom. It is private in the
// .gomi, so generated code expects this lowercase backing name. Keeping
// the byte-level normalization here is deliberately small: the example's
// subject is the module layout, not Unicode slug semantics.
func normalize(style CaseStyle, text string) string {
	var b strings.Builder
	pendingDash := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		alnum := ('a' <= c && c <= 'z') || ('0' <= c && c <= '9')
		if alnum {
			if pendingDash && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingDash = false
			b.WriteByte(c)
			continue
		}
		pendingDash = b.Len() > 0
	}
	out := b.String()
	if _, ok := style.(CaseStyle_Upper); ok {
		return strings.ToUpper(out)
	}
	return out
}

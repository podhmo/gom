package syntax

// GroupingStarts maps the start offset of a token that immediately
// follows one or more opening parentheses to the outermost of those
// parentheses. Grouping parentheses produce no AST node, so typed
// expression spans start at the inner token; consumers that need to
// edit a whole argument use this token-derived index instead of
// guessing from whitespace or comments. The map may also contain
// non-expression parenthesis entries; callers consult it only at
// offsets already known to start an expression.
func GroupingStarts(src []byte, file string) map[int]int {
	res := lex(src, file)
	out := map[int]int{}
	for i, tok := range res.toks {
		if tok.kind == tokEOF || tok.kind == tokNL || tok.kind == tokNewline {
			continue
		}
		j := i - 1
		if j < 0 || res.toks[j].kind != tokLParen {
			continue
		}
		outer := j
		for outer-1 >= 0 && res.toks[outer-1].kind == tokLParen {
			outer--
		}
		out[tok.start] = res.toks[outer].start
	}
	return out
}

package syntax

import "sort"

// Layout maps byte offsets in one source file to source lines and
// byte columns. It is parser-provided trivia for layout-sensitive
// diagnostics; positions in the AST itself remain byte offsets.
type Layout struct {
	starts    []int
	firstCols []int
	len       int
}

func newLayout(src []byte) *Layout {
	starts := []int{0}
	for i, b := range src {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	firstCols := make([]int, len(starts))
	for i, start := range starts {
		pos := start
		for pos < len(src) && (src[pos] == ' ' || src[pos] == '\t') {
			pos++
		}
		firstCols[i] = pos - start + 1
	}
	return &Layout{starts: starts, firstCols: firstCols, len: len(src)}
}

// LineCol returns the 1-based line and byte column of offset. The
// column is a byte count, not the display column of diagnostics; it is
// suitable for comparing indentation depth because leading whitespace
// is ASCII in source layout.
func (l *Layout) LineCol(offset int) (line, col int) {
	if l == nil {
		return 0, 0
	}
	offset = max(0, min(offset, l.len))
	i := sort.Search(len(l.starts), func(i int) bool {
		return l.starts[i] > offset
	}) - 1
	return i + 1, offset - l.starts[i] + 1
}

// StatementLineCol returns the line and byte column of the first
// non-whitespace byte on the line containing offset. Grouping
// parentheses produce no AST node, so an expression span can start
// inside the parentheses; comparing this first-token column keeps the
// continuation heuristic tied to the visible indentation of the whole
// statement rather than the inner expression.
func (l *Layout) StatementLineCol(offset int) (line, col int) {
	line, _ = l.LineCol(offset)
	if line == 0 {
		return 0, 0
	}
	return line, l.firstCols[line-1]
}

// LineCount returns the number of lines in the file. A trailing
// newline leaves a final empty line, matching diag.LineIndex.
func (l *Layout) LineCount() int {
	if l == nil {
		return 0
	}
	return len(l.starts)
}

// LineBounds returns the byte range [start, end) covering the 1-based
// line, excluding the line terminator. line is clamped into
// [1, LineCount].
func (l *Layout) LineBounds(line int) (start, end int) {
	if l == nil || len(l.starts) == 0 {
		return 0, 0
	}
	line = max(1, min(line, len(l.starts)))
	start = l.starts[line-1]
	if line < len(l.starts) {
		end = l.starts[line] - 1 // drop the '\n'
	} else {
		end = l.len
	}
	return start, end
}

// StartsLine reports whether offset is the first non-whitespace byte
// of its line.
func (l *Layout) StartsLine(offset int) bool {
	if l == nil {
		return false
	}
	line, col := l.LineCol(offset)
	if line == 0 {
		return false
	}
	return col == l.firstCols[line-1]
}

// Len returns the source length in bytes.
func (l *Layout) Len() int {
	if l == nil {
		return 0
	}
	return l.len
}

// HasTrailingNewline reports whether the source ends in '\n'.
func (l *Layout) HasTrailingNewline() bool {
	return l != nil && l.len > 0 && l.starts[len(l.starts)-1] == l.len
}

package resolve

import (
	"fmt"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/syntax"
)

// importFixFor returns the safe fix that inserts candidate's default
// short-name import into the current file. The insertion point is
// derived from the parsed import declarations and line trivia rather
// than from the diagnostic use site, so simultaneous uses of the same
// module produce the same edit and gom fix can coalesce them.
func (r *resolver) importFixFor(d diag.Diagnostic, c importableModuleCandidate) diag.Diagnostic {
	pos, text, newGroup, ok := r.importInsertion(c)
	if !ok {
		return d
	}
	file := r.fileAST.Sp.File
	if file == "" {
		file = d.Span.File
	}
	path := c.name
	return d.AddFix(diag.Fix{
		Title:         fmt.Sprintf("add import %q", path),
		Applicability: diag.ApplicabilitySafe,
		Edits: []diag.Edit{{
			Span: diag.SpanIn(file, pos, pos),
			Text: text,
		}},
		Import: &diag.ImportEdit{
			Path:     path,
			Name:     path,
			Go:       false,
			NewGroup: newGroup,
		},
	})
}

// moduleImported reports whether candidate's package is already
// imported by this file, under any alias. Written stdlib short paths
// and the canonical path the loader resolved both count: either one
// is enough to make a second default-name import a duplicate.
func (r *resolver) moduleImported(c importableModuleCandidate) bool {
	if r.fileAST == nil {
		return false
	}
	for _, decl := range r.fileAST.Decls {
		im, ok := decl.(*syntax.ImportDecl)
		if !ok || im.Go {
			continue
		}
		if im.Path == c.name || im.Path == c.path || r.importPaths[im] == c.path {
			return true
		}
	}
	return false
}

type importSortKey struct {
	path string
	go_  bool
	name string
}

func importKeyOf(im *syntax.ImportDecl) importSortKey {
	name := ""
	if im.Name != nil {
		name = im.Name.Name
	}
	return importSortKey{path: im.Path, go_: im.Go, name: name}
}

func importKeyLess(a, b importSortKey) bool {
	if a.path != b.path {
		return a.path < b.path
	}
	if a.go_ != b.go_ {
		return a.go_ // gom fmt sorts Go imports before non-Go imports of one path
	}
	return a.name < b.name
}

// importInsertion computes where candidate's `import "name"` clause
// belongs. Existing imports use the formatter's path/go/name ordering;
// a file with no imports gets a new import group before its first
// declaration. Leading line-comment blocks move with the declaration
// they introduce. A block comment in that leading position has no
// machine-readable ownership boundary, so no safe fix is offered.
func (r *resolver) importInsertion(c importableModuleCandidate) (pos int, text string, newGroup bool, ok bool) {
	f := r.fileAST
	if f == nil || f.Layout == nil || !f.Sp.Valid() {
		return 0, "", false, false
	}
	line := fmt.Sprintf("import %q\n", c.name)
	key := importSortKey{path: c.name, name: c.name}

	var imports []*syntax.ImportDecl
	var firstDecl syntax.Decl
	for _, decl := range f.Decls {
		if im, ok := decl.(*syntax.ImportDecl); ok {
			imports = append(imports, im)
			continue
		}
		if firstDecl == nil {
			firstDecl = decl
		}
	}

	if len(imports) == 0 {
		if firstDecl == nil {
			// A declaration-less file has no stable declaration boundary to
			// anchor the import group before. Keep the rare shape out of the
			// safe-fix surface rather than guessing trailing whitespace.
			return 0, "", false, false
		}
		start := leadingDeclStart(firstDecl)
		pos, ok := r.leadingLineCommentStart(start)
		if !ok {
			return 0, "", false, false
		}
		return pos, line + "\n", true, !r.inBlockComment(pos)
	}

	for i := 1; i < len(imports); i++ {
		if importKeyLess(importKeyOf(imports[i]), importKeyOf(imports[i-1])) {
			// No single insertion can make an already unsorted import run
			// canonical. Reordering the run is comment-ownership-sensitive
			// and belongs to gom fmt, not to this safe fix.
			return 0, "", false, false
		}
	}

	newBefore := -1
	for i, im := range imports {
		if importKeyLess(key, importKeyOf(im)) {
			newBefore = i
			break
		}
	}
	if newBefore >= 0 {
		target := imports[newBefore]
		if !f.Layout.StartsLine(target.Sp.Start) {
			// A same-line `package ...; import ...` prefix has no safe
			// line boundary at which a new import can be inserted before
			// the existing one without moving it ahead of the package clause.
			return 0, "", false, false
		}
		pos = lineStart(f.Layout, target.Sp.Start)
		if newBefore > 0 {
			// Above a later import, consecutive own-line comments are the
			// import's leading documentation in the formatter's ownership
			// model. Inserting after them would transfer that ownership to
			// the newly inserted import.
			adj, ok := r.leadingLineCommentStart(pos)
			if !ok {
				return 0, "", false, false
			}
			pos = adj
		}
		return pos, line, false, !r.inBlockComment(pos)
	}

	last := imports[len(imports)-1]
	endOff := max(last.Sp.End-1, last.Sp.Start)
	lineNo, _ := f.Layout.LineCol(endOff)
	_, lineEnd := f.Layout.LineBounds(lineNo)
	if lineNo < f.Layout.LineCount() {
		// LineBounds excludes the newline, so end+1 is the next line's
		// first byte (or EOF when the next line is the final empty line).
		return lineEnd + 1, line, false, !r.inBlockComment(lineEnd + 1)
	}
	prefix := ""
	if !f.Layout.HasTrailingNewline() {
		prefix = "\n"
	}
	return lineEnd, prefix + line, false, !r.inBlockComment(lineEnd)
}

// inBlockComment reports whether offset lies inside a block comment.
// Import insertion is line-based, while block comments can span lines;
// without this guard an insertion at the next physical line can land
// inside the comment text.
func (r *resolver) inBlockComment(offset int) bool {
	if r.fileAST == nil {
		return false
	}
	for _, c := range r.fileAST.Comments {
		if c.Kind == syntax.CommentBlock && c.Sp.Start <= offset && offset < c.Sp.End {
			return true
		}
	}
	return false
}

func lineStart(layout *syntax.Layout, offset int) int {
	line, _ := layout.LineCol(offset)
	start, _ := layout.LineBounds(line)
	return start
}

// leadingDeclStart returns the first byte owned by a declaration,
// including attributes and doc/embed comments that the declaration's
// own span does not cover.
func leadingDeclStart(decl syntax.Decl) int {
	start := decl.Span().Start
	lower := func(sp diag.Span) {
		if sp.Valid() && sp.Start < start {
			start = sp.Start
		}
	}
	switch d := decl.(type) {
	case *syntax.FnDecl:
		lower(d.AttrSp)
		if d.Doc != nil {
			lower(d.Doc.Sp)
		}
	case *syntax.LetDecl:
		lower(d.AttrSp)
		if d.Doc != nil {
			lower(d.Doc.Sp)
		}
		for _, c := range d.Embed {
			lower(c.Sp)
		}
	case *syntax.TypeDecl:
		if d.Doc != nil {
			lower(d.Doc.Sp)
		}
	case *syntax.ExternDecl, *syntax.TestDecl, *syntax.ImportDecl:
	default:
		panic("unreachable")
	}
	return start
}

// leadingLineCommentStart walks upward over contiguous own-line //
// and /// comment lines. It returns false when a block comment is part
// of the contiguous leading trivia: without source text ownership of
// a block comment boundary is ambiguous, so the insertion is not a
// safe fix.
func (r *resolver) leadingLineCommentStart(pos int) (int, bool) {
	f := r.fileAST
	layout := f.Layout
	line, _ := layout.LineCol(pos)
	adjusted := pos
	for line > 1 {
		prev := line - 1
		start, end := layout.LineBounds(prev)
		if start == end {
			break // blank line: the comment chain is not contiguous
		}
		var lineComment *syntax.Comment
		block := false
		for _, c := range f.Comments {
			cs, _ := layout.LineCol(c.Sp.Start)
			ce, _ := layout.LineCol(max(c.Sp.End-1, c.Sp.Start))
			if c.Kind == syntax.CommentBlock && cs <= prev && prev <= ce {
				block = true
				continue
			}
			if c.Kind != syntax.CommentBlock && cs == prev && layout.StartsLine(c.Sp.Start) {
				lineComment = c
			}
		}
		if block {
			return pos, false
		}
		if lineComment == nil {
			break
		}
		adjusted = start
		line = prev
	}
	return adjusted, true
}

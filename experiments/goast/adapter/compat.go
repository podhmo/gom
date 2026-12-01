package adapter

import (
	"fmt"
	"io"
	"os"

	gomast "github.com/podhmo/gom/experiments/goast/ast"
	stdast "go/ast"
	"go/token"
)

// Print prints a core AST node using go/ast's syntax-tree printer.
func Print(fset *token.FileSet, node gomast.Node) error {
	return Fprint(os.Stdout, fset, node, stdast.NotNilFilter)
}

// Fprint prints a core AST node by converting it at the Go boundary and
// delegating to go/ast.Fprint.
func Fprint(w io.Writer, fset *token.FileSet, node gomast.Node, filter stdast.FieldFilter) error {
	converted, err := ToGoNode(node)
	if err != nil {
		return err
	}
	return stdast.Fprint(w, fset, converted, filter)
}

// NewCommentMap delegates comment association to go/ast.NewCommentMap. The
// returned map is keyed by converted go/ast nodes, not core nodes.
func NewCommentMap(fset *token.FileSet, node gomast.Node, comments []*gomast.CommentGroup) (stdast.CommentMap, error) {
	converted, err := ToGoNode(node)
	if err != nil {
		return nil, err
	}
	stdComments := make([]*stdast.CommentGroup, 0, len(comments))
	for _, comment := range comments {
		convertedComment, err := ToGoNode(gomast.Node_NodeCommentGroup{V0: comment})
		if err != nil {
			return nil, err
		}
		group, ok := convertedComment.(*stdast.CommentGroup)
		if !ok {
			return nil, fmt.Errorf("converted %T is not *ast.CommentGroup", convertedComment)
		}
		stdComments = append(stdComments, group)
	}
	return stdast.NewCommentMap(fset, converted, stdComments), nil
}

// SortImports sorts imports through the go/ast implementation and copies the
// resulting syntax tree back into f. Like the rest of this adapter, object
// resolution state is outside the conversion boundary.
func SortImports(fset *token.FileSet, file *gomast.File) error {
	if file == nil {
		return nil
	}
	converted, err := ToGoNode(gomast.Node_NodeFile{V0: file})
	if err != nil {
		return err
	}
	stdFile, ok := converted.(*stdast.File)
	if !ok {
		return fmt.Errorf("converted %T is not *ast.File", converted)
	}
	stdast.SortImports(fset, stdFile)
	roundTripped, err := FromGoNode(stdFile)
	if err != nil {
		return err
	}
	wrapper, ok := roundTripped.(gomast.Node_NodeFile)
	if !ok {
		return fmt.Errorf("round-tripped %T is not a core file", roundTripped)
	}
	*file = *wrapper.V0
	return nil
}

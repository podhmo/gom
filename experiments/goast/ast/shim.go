package ast

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/podhmo/gom/rt"
	"github.com/podhmo/gom/stdlib/list"
)

// ChanDir bit values mirror go/ast. Gom cannot declare uppercase
// package-level constants, so these Go-facing constants stay in the shim.
const (
	SEND ChanDir = 1
	RECV ChanDir = 2
)

// ObjKind values mirror go/ast.
const (
	Bad ObjKind = iota
	Pkg
	Con
	Typ
	Var
	Fun
	Lbl
)

func anyIsNil(x any) bool { return x == nil }

func sliceOfList[T any](xs list.List[T]) []T { return append([]T(nil), xs...) }

func sliceAppend[T any](xs []T, x T) []T { return append(xs, x) }

func sliceConcat[T any](xs []T, ys []T) []T { return append(append([]T(nil), xs...), ys...) }

func mapStringEntries[T any](m map[string]T) list.List[rt.Tuple2[string, T]] {
	out := make(list.List[rt.Tuple2[string, T]], 0, len(m))
	for k, v := range m {
		out = append(out, rt.Tuple2[string, T]{V0: k, V1: v})
	}
	return out
}

func filterSlice[T any](xs []T, keep func(T) bool) []T {
	j := 0
	for _, x := range xs {
		if keep(x) {
			xs[j] = x
			j++
		}
	}
	return xs[:j]
}

func setFieldNames(x *Field, xs []*Ident) struct{}             { x.Names = xs; return struct{}{} }
func setFieldListList(x *FieldList, xs []*Field) struct{}      { x.List = xs; return struct{}{} }
func SetCompositeElts(x *CompositeLit, xs []GExpr) struct{}    { x.Elts = xs; return struct{}{} }
func setCompositeIncomplete(x *CompositeLit, v bool) struct{}  { x.Incomplete = v; return struct{}{} }
func setStructIncomplete(x *StructType, v bool) struct{}       { x.Incomplete = v; return struct{}{} }
func setInterfaceIncomplete(x *InterfaceType, v bool) struct{} { x.Incomplete = v; return struct{}{} }
func setValueSpecNames(x *ValueSpec, xs []*Ident) struct{}     { x.Names = xs; return struct{}{} }
func SetValueSpecValues(x *ValueSpec, xs []GExpr) struct{}     { x.Values = xs; return struct{}{} }
func SetGenDeclSpecs(x *GenDecl, xs []GSpec) struct{}          { x.Specs = xs; return struct{}{} }
func SetFileDecls(x *File, xs []GDecl) struct{}                { x.Decls = xs; return struct{}{} }

func trimLeftSpace(s string) string  { return strings.TrimLeftFunc(s, unicode.IsSpace) }
func trimRightSpace(s string) string { return strings.TrimRightFunc(s, unicode.IsSpace) }
func indexSpace(s string) int64      { return int64(strings.IndexFunc(s, unicode.IsSpace)) }
func quotedPrefix(s string) rt.Tuple2[string, bool] {
	q, err := strconv.QuotedPrefix(s)
	return rt.Tuple2[string, bool]{V0: q, V1: err == nil}
}
func unquote(s string) string { v, _ := strconv.Unquote(s); return v }
func startsUnicodeSpace(s string) bool {
	if s == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsSpace(r)
}

type MergeMode uint

const (
	FilterFuncDuplicates MergeMode = 1 << iota
	FilterUnassociatedComments
	FilterImportDuplicates
)

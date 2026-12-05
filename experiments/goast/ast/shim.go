package ast

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/podhmo/gom/rt"
	"github.com/podhmo/gom/stdlib/list"
)

func anyIsNil(x any) bool { return x == nil }

func sliceOfList[T any](xs list.List[T]) []T { return append([]T(nil), xs...) }

func sliceAppend[T any](xs []T, x T) []T { return append(xs, x) }

func mapStringEntries[T any](m map[string]T) list.List[rt.Tuple2[string, T]] {
	out := make(list.List[rt.Tuple2[string, T]], 0, len(m))
	for k, v := range m {
		out = append(out, rt.Tuple2[string, T]{V0: k, V1: v})
	}
	return out
}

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

package ast

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/podhmo/gom/rt"
)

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

package ast

import (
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

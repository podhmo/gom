package parser

import "github.com/podhmo/gom/stdlib/list"

func sliceOfList[T any](xs list.List[T]) []T { return append([]T(nil), xs...) }

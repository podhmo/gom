package parser

import (
	"go/build/constraint"

	"github.com/podhmo/gom/stdlib/list"
)

func sliceOfList[T any](xs list.List[T]) []T { return append([]T(nil), xs...) }

func goBuildVersion(lit string) string {
	x, err := constraint.Parse(lit)
	if err != nil {
		return ""
	}
	return constraint.GoVersion(x)
}

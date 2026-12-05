package parser

import (
	"go/build/constraint"
)

func goBuildVersion(lit string) string {
	x, err := constraint.Parse(lit)
	if err != nil {
		return ""
	}
	return constraint.GoVersion(x)
}

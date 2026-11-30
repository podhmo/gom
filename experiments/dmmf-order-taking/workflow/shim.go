package workflow

import (
	"github.com/podhmo/gom/experiments/dmmf-order-taking/adapter"

	"github.com/podhmo/gom/stdlib/result"
)

// protect backs the gom @extern `protect`. Gom's `Unit -> b` function
// value is a `func(struct{}) T` on the Go side, so this adapts it to
// adapter.Protect's `func() T` and boxes the outcome as a Result.
func protect[T any](f func(struct{}) T) (out result.Result[T, error]) {
	v, err := adapter.Protect(func() T { return f(struct{}{}) })
	if err != nil {
		return result.Err[T, error](err)
	}
	return result.Ok[T, error](v)
}

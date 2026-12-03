package main

import (
	"context"

	"github.com/podhmo/gom/rt"
)

type userKey struct{}

func withUser(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, userKey{}, value)
}

func userFrom(ctx context.Context) rt.Tuple2[string, bool] {
	value, ok := ctx.Value(userKey{}).(string)
	return rt.Tuple2[string, bool]{V0: value, V1: ok}
}

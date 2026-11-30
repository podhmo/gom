// Package adapter holds small hand-written Go helpers the Gom side
// calls into. Protect recovers a panic from fn and returns it as an
// error, so an unreliable "external service" call cannot crash the
// pipeline.
package adapter

import "fmt"

// Protect calls fn and converts a panic into an error.
func Protect[T any](fn func() T) (out T, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	out = fn()
	return out, nil
}

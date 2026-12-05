package tutorial_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/podhmo/gom/internal/testbin"
)

// TestMain registers rt/stdlib implementation inputs once for tests that
// run the gom CLI as a child process; those packages are otherwise read
// only by grandchildren such as go test or go run.
func TestMain(m *testing.M) {
	root, err := filepath.Abs("..")
	if err != nil {
		panic(err)
	}
	os.Exit(testbin.RunTestMainWithGomRuntime(m, "", root, os.Environ()))
}

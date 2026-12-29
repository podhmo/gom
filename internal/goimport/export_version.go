package goimport

import (
	"fmt"
	"go/types"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/resolve"
)

// importGoPackage converts the one known user-actionable gcimporter
// panic into a Loader error. go/internal/gcimporter reports a too-new
// unified export-data version by panicking with an error value; every
// other panic is an internal decoder/compiler bug and is repanicked
// unchanged.
func importGoPackage(imp types.Importer, path, gobin, dir string) (pkg *types.Package, err error) {
	defer func() {
		if r := recover(); r != nil {
			if ie, ok := exportDataVersionMismatchError(r, gobin, dir); ok {
				err = ie
				return
			}
			panic(r)
		}
	}()
	return imp.Import(path)
}

func exportDataVersionMismatchError(recovered any, gobin, dir string) (*resolve.ImportResolutionError, bool) {
	msg := fmt.Sprint(recovered)
	pkgPath, ok := exportDataVersionPanicPackage(msg)
	if !ok {
		return nil, false
	}

	e := &resolve.ImportResolutionError{
		Reason:          msg,
		UnderlyingError: msg,
		Class:           resolve.ImportFailureExportDataVersionMismatch,
		NextAction:      exportDataVersionNextAction(gobin, dir),
	}
	fillImportModuleContext(e, dir, pkgPath)
	return e, true
}

// exportDataVersionPanicPackage recognizes only pkgbits.NewPkgDecoder's
// exact too-new-version panic shape and returns the package named in it.
// The path need not be the import clause's root: a future decoder may
// recurse into a dependency before hitting the mismatch.
func exportDataVersionPanicPackage(msg string) (string, bool) {
	const prefix = "cannot decode "
	const middle = ", export data version "
	const suffix = " is greater than maximum supported version "
	if !strings.HasPrefix(msg, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(msg, prefix)
	quoted, rest, ok := strings.Cut(rest, middle)
	if !ok {
		return "", false
	}
	pkgPath, err := strconv.Unquote(quoted)
	if err != nil {
		return "", false
	}
	got, max, ok := strings.Cut(rest, suffix)
	if !ok {
		return "", false
	}
	if _, err := strconv.Atoi(got); err != nil {
		return "", false
	}
	if _, err := strconv.Atoi(max); err != nil {
		return "", false
	}
	return pkgPath, true
}

func exportDataVersionNextAction(gobin, dir string) string {
	producer := goToolchainVersion(gobin, dir)
	current := runtime.Version()
	pin := ""
	if strings.HasPrefix(current, "go") {
		pin = fmt.Sprintf(", or rerun with `GOTOOLCHAIN=%s` when the module permits that toolchain", current)
	}
	if producer != "" {
		return fmt.Sprintf("use a gom binary built with Go %s or newer%s", strings.TrimPrefix(producer, "go"), pin)
	}
	if pin != "" {
		return "use a gom binary built with a Go toolchain new enough for the dependency export data" + pin
	}
	return "use a gom binary built with a Go toolchain new enough for the dependency export data"
}

func goToolchainVersion(gobin, dir string) string {
	cmd := exec.Command(gobin, "env", "GOVERSION")
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	v := strings.TrimSpace(string(out))
	if !strings.HasPrefix(v, "go") {
		return ""
	}
	return v
}

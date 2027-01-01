package goimport

import (
	"os"
	"strings"
)

// The compile-time loader treats GOFLAGS=-mod=mod as a request to
// resolve through the module graph rather than vendor/, not as
// permission for a compile to edit go.mod or go.sum. Replacing it
// with readonly keeps the same non-vendor resolution mode while
// surfacing missing requirements as ordinary go list errors.
func effectiveGOFLAGS(gobin string) string {
	// The go command treats an empty GOFLAGS environment value as
	// unset, so the GOENV file still applies in that case.
	if flags := os.Getenv("GOFLAGS"); flags != "" {
		return flags
	}
	return toolchainEnv(gobin).goflags
}

func effectiveModValue(goflags string) string {
	mod := ""
	fields := strings.Fields(goflags)
	for i, f := range fields {
		f = strings.TrimLeft(f, "-")
		if f == "mod" {
			if i+1 < len(fields) {
				mod = fields[i+1]
			}
		} else if v, ok := strings.CutPrefix(f, "mod="); ok {
			mod = v
		}
	}
	return mod
}

// ReadonlyModuleFlagsForGOFLAGS rewrites a -mod=mod request to
// readonly resolution. Other module modes stay untouched so the
// go command's default vendor selection and explicit vendor mode
// still apply.
func ReadonlyModuleFlagsForGOFLAGS(goflags string) []string {
	if effectiveModValue(goflags) == "mod" {
		return []string{"-mod=readonly"}
	}
	return nil
}

// ReadonlyModuleFlags applies ReadonlyModuleFlagsForGOFLAGS to the
// effective GOFLAGS of gobin.
func ReadonlyModuleFlags(gobin string) []string {
	return ReadonlyModuleFlagsForGOFLAGS(effectiveGOFLAGS(gobin))
}

func goListExportArgs(gobin string, paths ...string) []string {
	args := []string{"list"}
	args = append(args, ReadonlyModuleFlags(gobin)...)
	args = append(args, "-export", "-deps", "-f", goListExportTemplate)
	return append(args, paths...)
}

package goimport

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/podhmo/gom/internal/resolve"
)

// goListImportError preserves the raw `go list` failure while adding
// the module facts a user needs to choose the next command. Every
// classification is deliberately conservative: only exact, common Go
// tool message shapes produce a class or fix command; unknown output
// still reaches E0203 through Reason/UnderlyingError unchanged.
func goListImportError(dir, path, stderr string) error {
	underlying := strings.TrimSpace(stderr)
	e := &resolve.ImportResolutionError{
		Reason:          fmt.Sprintf("go list -export %s: %s", path, underlying),
		UnderlyingError: underlying,
	}
	fillImportModuleContext(e, dir, path)
	classifyGoListImportError(e, path)
	return e
}

// fillImportModuleContext reads the nearest go.mod/go.sum without
// asking the Go toolchain for more resolution. This is display context
// only: it must not change which package loads or which command runs.
func fillImportModuleContext(e *resolve.ImportResolutionError, dir, importPath string) {
	if dir == "" {
		if wd, err := os.Getwd(); err == nil {
			dir = wd
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	root, gomod, ok := nearestGoMod(abs)
	if !ok {
		e.RequireState = "no_module"
		e.GoSumState = "no_module"
		return
	}
	e.ModuleRoot = root
	modulePath, requires := parseGoModRequirements(string(gomod))
	e.ModulePath = modulePath

	if modulePath != "" && (importPath == modulePath || strings.HasPrefix(importPath, modulePath+"/")) {
		e.RequireState = "main_module"
		e.GoSumState = "not_applicable"
		return
	}
	first, _, _ := strings.Cut(importPath, "/")
	if !strings.Contains(first, ".") {
		// Standard-library-style paths are outside module requirements.
		e.RequireState = "not_applicable"
		e.GoSumState = "not_applicable"
		return
	}

	reqMod, reqVersion := owningRequirement(importPath, requires)
	if reqMod == "" {
		e.RequireState = "missing"
		e.GoSumState = "missing"
		return
	}
	e.RequireState = "present"
	e.RequiredModule = reqMod
	e.GoSumState = goSumState(root, reqMod, reqVersion)
}

func nearestGoMod(dir string) (root string, data []byte, ok bool) {
	for {
		path := filepath.Join(dir, "go.mod")
		if b, err := os.ReadFile(path); err == nil {
			return dir, b, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil, false
		}
		dir = parent
	}
}

// parseGoModRequirements is a small read-only scanner for the ordinary
// module line plus single-line and block require forms. It is not a
// replacement for x/mod's parser: malformed or unusual files simply
// yield partial/unknown context while the raw go list error remains.
func parseGoModRequirements(src string) (modulePath string, requires map[string]string) {
	requires = map[string]string{}
	inRequireBlock := false
	for line := range strings.Lines(src) {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if inRequireBlock {
			if fields[0] == ")" {
				inRequireBlock = false
				continue
			}
			if len(fields) >= 2 {
				requires[fields[0]] = fields[1]
			}
			continue
		}
		switch fields[0] {
		case "module":
			if len(fields) >= 2 {
				modulePath = fields[1]
			}
		case "require":
			if len(fields) == 2 && fields[1] == "(" {
				inRequireBlock = true
			} else if len(fields) >= 3 {
				requires[fields[1]] = fields[2]
			}
		}
	}
	return modulePath, requires
}

func owningRequirement(importPath string, requires map[string]string) (modulePath, version string) {
	for path, v := range requires {
		if importPath == path || strings.HasPrefix(importPath, path+"/") {
			if len(path) > len(modulePath) {
				modulePath, version = path, v
			}
		}
	}
	return modulePath, version
}

func goSumState(root, modulePath, version string) string {
	b, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		return "missing"
	}
	zipSum, modSum := false, false
	for line := range strings.Lines(string(b)) {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != modulePath {
			continue
		}
		if fields[1] == version {
			zipSum = true
		}
		if fields[1] == version+"/go.mod" {
			modSum = true
		}
	}
	if zipSum {
		return "present"
	}
	if modSum {
		return "go_mod_only"
	}
	return "missing"
}

func classifyGoListImportError(e *resolve.ImportResolutionError, importPath string) {
	raw := e.UnderlyingError
	lines := 0
	for line := range strings.Lines(raw) {
		if strings.TrimSpace(line) != "" {
			lines++
		}
	}
	if lines > 2 {
		// A batched or compounded toolchain failure is not one of the
		// exact single-package shapes below. Keep it raw rather than
		// attributing another package's remediation to this import.
		return
	}

	if strings.HasPrefix(raw, "no required module provides package "+importPath+": go.mod file not found") {
		e.Class = resolve.ImportFailureNoGoModule
	} else if strings.HasPrefix(raw, "no required module provides package "+importPath+";") {
		e.Class = resolve.ImportFailureMissingModule
		e.FixCommand = continuationCommand(raw, "go get ")
		if e.FixCommand == "" {
			e.FixCommand = "go get " + importPath
		}
	} else if strings.HasPrefix(raw, "cannot find module providing package "+importPath+": import lookup disabled by -mod=readonly") {
		e.Class = resolve.ImportFailureMissingModule
		e.FixCommand = "go get " + importPath
	} else if strings.HasPrefix(raw, "missing go.sum entry for module providing package ") ||
		strings.Contains(raw, ": missing go.sum entry for go.mod file") {
		e.Class = resolve.ImportFailureMissingGoSum
		e.FixCommand = continuationCommand(raw, "go mod download ")
		if e.FixCommand == "" && e.RequiredModule != "" {
			e.FixCommand = "go mod download " + e.RequiredModule
		}
	} else if (strings.HasPrefix(raw, "package ") && strings.Contains(raw, " is not in std (")) ||
		strings.Contains(raw, "but does not contain package") {
		e.Class = resolve.ImportFailureNoSuchPackage
	}

	// Go sometimes reports "no required module" even when the import
	// path sits under the main module or an already-required module:
	// the module exists, but the package inside it does not. Prefer the
	// filesystem-backed module state over that ambiguous wording.
	if e.Class == resolve.ImportFailureMissingModule &&
		(e.RequireState == "main_module" || e.RequireState == "present") {
		e.Class = resolve.ImportFailureNoSuchPackage
		e.FixCommand = ""
	}
}

func continuationCommand(raw, prefix string) string {
	for line := range strings.Lines(raw) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

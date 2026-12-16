package gomimport

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/podhmo/gom/internal/resolve"
)

// gomImportError preserves the loader's original Reason while attaching
// the importing module context and a conservative next action. The classes
// here describe Gom interface loading; they deliberately do not reuse the
// `import go` checksum/requirement classification.
func (l *Loader) gomImportError(path, class, reason, underlying, nextAction, packageDir string) *resolve.ImportResolutionError {
	e := &resolve.ImportResolutionError{
		Reason:          reason,
		UnderlyingError: underlying,
		Class:           class,
		NextAction:      nextAction,
		PackageDir:      packageDir,
	}
	if modPath, modDir, err := l.module(); err == nil {
		e.ModulePath = modPath
		e.ModuleRoot = modDir
	}
	return e
}

func (l *Loader) missingGomiError(path, dir string, cause error) error {
	next := "add or publish exactly one .gomi interface in the imported package"
	e := l.gomImportError(path, resolve.ImportFailureMissingGomi, cause.Error(), "", next, dir)
	if fix := l.gomInfoFixCommand(path, dir); fix != "" {
		e.FixCommand = fix
		e.NextAction = ""
	}
	return e
}

// gomInfoFixCommand offers a concrete regeneration command only for a
// main-module package that already has .gom sources. External module-cache
// copies are not the user's edit target, and a directory without .gom has
// nothing `gom info` can draft from.
func (l *Loader) gomInfoFixCommand(path, dir string) string {
	modPath, modDir, err := l.module()
	if err != nil || (path != modPath && !strings.HasPrefix(path, modPath+"/")) {
		return ""
	}
	if ms, err := filepath.Glob(filepath.Join(dir, "*.gom")); err != nil || len(ms) == 0 {
		return ""
	}
	rel, err := filepath.Rel(modDir, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return "gom info " + filepath.ToSlash(rel)
}

func (l *Loader) unreadableGomiError(path, dir string, cause error) error {
	return l.gomImportError(path, resolve.ImportFailureUnreadableGomi, cause.Error(), cause.Error(), "make the .gomi interface readable", dir)
}

func (l *Loader) moduleGraphError(path string, cause error) error {
	reason := cause.Error()
	underlying := strings.TrimSpace(strings.TrimPrefix(reason, "go list -m: "))
	class := resolve.ImportFailureModuleGraphUnavailable
	next := "fix the module graph reported by `go list -m` and retry"
	if strings.Contains(underlying, "go.mod file not found") {
		class = resolve.ImportFailureNoGoModule
		next = "run `gom init` at the intended module root"
	}
	return l.gomImportError(path, class, reason, underlying, next, "")
}

func (l *Loader) notInModuleGraphError(path string) error {
	reason := fmt.Sprintf("package %q is not importable from %q — no module in the build list provides it", path, l.cfg.Dir)
	return l.gomImportError(path, resolve.ImportFailureNotInModuleGraph, reason, "", "add the owning module to the build list (require, replace, or workspace use)", "")
}

package testbin

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TrackGoInputs registers the actual module inputs of a subprocess Go
// build with Go's test cache. Compiler dependencies alone omit packages
// imported only by generated Go (notably rt and stdlib). Directories are
// read as well as files so adding a source file to an already-used package
// cannot leave a cached success intact.
func TrackGoInputs(t testing.TB, gobin, dir string, env []string, patterns ...string) {
	t.Helper()
	if err := TrackGoInputsError(gobin, dir, env, patterns...); err != nil {
		t.Fatalf("tracking Go inputs: %v", err)
	}
}

// TrackGoInputsError is the TestMain-compatible form of TrackGoInputs.
func TrackGoInputsError(gobin, dir string, env []string, patterns ...string) error {
	if len(patterns) == 0 {
		patterns = []string{"."}
	}
	// -f avoids the full -json package dump: emitting and decoding a
	// struct per dependency dominated this helper's runtime.
	const listFields = `{{.Dir}}|{{range .GoFiles}}{{printf "%q" .}} {{end}}|{{range .CgoFiles}}{{printf "%q" .}} {{end}}|{{range .SFiles}}{{printf "%q" .}} {{end}}|{{range .HFiles}}{{printf "%q" .}} {{end}}|{{range .SysoFiles}}{{printf "%q" .}} {{end}}|{{range .EmbedFiles}}{{printf "%q" .}} {{end}}|{{if .Module}}{{.Module.GoMod}}|{{.Module.Dir}}{{end}}`
	args := append([]string{"list", "-deps", "-f", listFields}, patterns...)
	cmd := exec.Command(gobin, args...)
	cmd.Dir = dir
	cmd.Env = env
	output, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("listing Go dependencies: %w\n%s", err, exit.Stderr)
		}
		return fmt.Errorf("listing Go dependencies: %w", err)
	}
	seen := map[string]bool{}
	read := func(path string, optional bool) error {
		if path == "" || seen[path] {
			return nil
		}
		seen[path] = true
		if _, err := os.ReadFile(path); err != nil && !(optional && os.IsNotExist(err)) {
			return fmt.Errorf("reading Go build input %s: %w", path, err)
		}
		return nil
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.Split(line, "|")
		if len(fields) < 9 || fields[7] == "" {
			continue // Standard-library inputs are tied to the test's Go toolchain.
		}
		pkgDir := fields[0]
		if _, err := os.ReadDir(pkgDir); err != nil {
			return fmt.Errorf("reading Go package directory %s: %w", pkgDir, err)
		}
		for _, files := range fields[1:7] {
			rest := strings.TrimSpace(files)
			for rest != "" {
				quoted, err := strconv.QuotedPrefix(rest)
				if err != nil {
					return fmt.Errorf("decoding Go build input list %q: %w", files, err)
				}
				file, err := strconv.Unquote(quoted)
				if err != nil {
					return fmt.Errorf("decoding Go build input %q: %w", quoted, err)
				}
				if err := read(filepath.Join(pkgDir, file), false); err != nil {
					return err
				}
				rest = strings.TrimSpace(strings.TrimPrefix(rest, quoted))
			}
		}
		if err := read(fields[7], false); err != nil {
			return err
		}
		if fields[8] != "" {
			if err := read(filepath.Join(fields[8], "go.sum"), true); err != nil {
				return err
			}
		}
	}
	return nil
}

// TrackFiles registers non-Go fixtures with Go's test cache. Directories
// are read as directories, not recursively; pass the package directory when
// addition of a sibling file must invalidate the test.
func TrackFiles(t testing.TB, paths ...string) {
	t.Helper()
	for _, path := range paths {
		st, err := os.Stat(path)
		if err != nil {
			t.Fatalf("reading test input %s: %v", path, err)
		}
		if st.IsDir() {
			if _, err := os.ReadDir(path); err != nil {
				t.Fatalf("reading test input directory %s: %v", path, err)
			}
			continue
		}
		if _, err := os.ReadFile(path); err != nil {
			t.Fatalf("reading test input %s: %v", path, err)
		}
	}
}

// GoCommandContext returns a go-command child process after registering
// pattern's module inputs with Go's test cache. The returned command is
// independent of the test lifetime; callers still own Run/Output/Wait.
func GoCommandContext(t testing.TB, ctx context.Context, gobin, dir string, env []string, pattern string, args ...string) *exec.Cmd {
	t.Helper()
	TrackGoInputs(t, gobin, dir, env, pattern)
	cmd := exec.CommandContext(ctx, gobin, args...)
	cmd.Dir = dir
	cmd.Env = env
	return cmd
}

func GoCommand(t testing.TB, gobin, dir string, env []string, pattern string, args ...string) *exec.Cmd {
	t.Helper()
	return GoCommandContext(t, context.Background(), gobin, dir, env, pattern, args...)
}

// RunTestMainWithGomRuntime tracks the runtime and Gom stdlib packages
// used only by child-process builds, then runs the package tests. It is
// for packages whose in-process compiler tests can otherwise reuse a
// stale cached success after rt or stdlib implementation changes.
func RunTestMainWithGomRuntime(m *testing.M, gobin, root string, env []string) int {
	if gobin == "" {
		var err error
		gobin, err = exec.LookPath("go")
		if err != nil {
			return m.Run()
		}
	}
	if err := TrackGoInputsError(gobin, root, env,
		"github.com/podhmo/gom/rt/...",
		"github.com/podhmo/gom/stdlib/...",
	); err != nil {
		fmt.Fprintf(os.Stderr, "tracking gom runtime test inputs: %v\n", err)
		return 1
	}
	return m.Run()
}

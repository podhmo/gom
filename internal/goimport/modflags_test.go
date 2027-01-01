package goimport

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadonlyModuleFlagsForGOFLAGS(t *testing.T) {
	for _, tc := range []struct {
		flags string
		want  bool
	}{
		{"", false},
		{"-mod=mod", true},
		{"-tags=x -mod=mod", true},
		{"-mod mod", true},
		{"-mod=mod -mod=vendor", false},
		{"-mod=readonly", false},
	} {
		got := ReadonlyModuleFlagsForGOFLAGS(tc.flags)
		if tc.want != (len(got) == 1 && got[0] == "-mod=readonly") {
			t.Errorf("ReadonlyModuleFlagsForGOFLAGS(%q) = %v, want readonly=%v", tc.flags, got, tc.want)
		}
	}
}

func TestGoExportModFlagDoesNotMutateGoMod(t *testing.T) {
	if testing.Short() {
		t.Skip("runs `go list`")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go toolchain on PATH")
	}
	t.Setenv("GOFLAGS", "-mod=mod")
	dir := t.TempDir()
	dep := filepath.Join(dir, "dep")
	app := filepath.Join(dir, "app")
	if err := os.MkdirAll(dep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(dep, "go.mod"): "module example.com/dep\n\ngo 1.27\n",
		filepath.Join(dep, "dep.go"): "package dep\n\nfunc F() int { return 1 }\n",
		filepath.Join(app, "go.mod"): "module example.com/app\n\ngo 1.27\n\nreplace example.com/dep => ../dep\n",
	}
	for path, src := range files {
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gomod := filepath.Join(app, "go.mod")
	before, err := os.ReadFile(gomod)
	if err != nil {
		t.Fatal(err)
	}

	_, _, _, _, err = goExport("go", app, "example.com/dep")
	if err == nil {
		t.Fatal("goExport resolved a replaced but unrequired module without reporting readonly module resolution")
	} else if !strings.Contains(err.Error(), "replaced but not required") && !strings.Contains(err.Error(), "-mod=readonly") {
		t.Fatalf("goExport error does not explain readonly module resolution: %v", err)
	}
	after, err := os.ReadFile(gomod)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("goExport mutated go.mod:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestGoExportModFlagStillUsesModuleGraph(t *testing.T) {
	if testing.Short() {
		t.Skip("runs `go list`")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go toolchain on PATH")
	}
	t.Setenv("GOFLAGS", "-mod=mod")
	dir := t.TempDir()
	dep := filepath.Join(dir, "dep")
	app := filepath.Join(dir, "app")
	if err := os.MkdirAll(dep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(dep, "go.mod"): "module example.com/dep\n\ngo 1.27\n",
		filepath.Join(dep, "dep.go"): "package dep\n\nfunc F() int { return 1 }\n",
		filepath.Join(app, "go.mod"): "module example.com/app\n\ngo 1.27\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n",
	}
	for path, src := range files {
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	export, _, _, _, err := goExport("go", app, "example.com/dep")
	if err != nil {
		t.Fatalf("goExport with required replacement: %v", err)
	}
	if export == "" {
		t.Fatal("goExport returned no export path for required replacement")
	}
}

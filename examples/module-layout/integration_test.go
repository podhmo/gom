package modulelayout_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/testbin"
)

func run(t *testing.T, dir, name string, args ...string) (string, string) {
	t.Helper()
	var cmd *exec.Cmd
	if filepath.Base(name) == "go" {
		pattern := "./..."
		if len(args) > 0 && !strings.HasPrefix(args[len(args)-1], "-") {
			pattern = args[len(args)-1]
		}
		cmd = testbin.GoCommand(t, name, dir, nil, pattern, args...)
	} else {
		cmd = testbin.Command(name, args...)
		cmd.Dir = dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s %v in %s: %v\nstdout:\n%s\nstderr:\n%s", name, args, dir, err, stdout.String(), stderr.String())
	}
	return stdout.String(), stderr.String()
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestModuleLayout exercises the nested-module example without adding the
// nested modules to the root module. It also checks that the committed
// publish artifacts match what the current compiler would regenerate.
func TestModuleLayout(t *testing.T) {
	if testing.Short() {
		t.Skip("long test: builds the gom compiler and nested modules")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	example := filepath.Join(root, "examples/module-layout")
	textkit := filepath.Join(example, "textkit")

	tmp := t.TempDir()
	gom := filepath.Join(tmp, "gom")
	run(t, root, "go", "build", "-o", gom, "./cmd/gom")

	testbin.TrackFiles(t,
		filepath.Join(textkit, "textkit.gom"),
		filepath.Join(textkit, "textkit.gomi"),
		filepath.Join(example, "gom-app", "main.gom"),
		filepath.Join(example, "cli", "cmd", "slugger", "main.gom"),
	)
	info, _ := run(t, root, gom, "info", "-o", "-", "examples/module-layout/textkit")
	if want := readFile(t, filepath.Join(textkit, "textkit.gomi")); info != want {
		t.Fatalf("textkit.gomi is stale\nwant:\n%s\ngot:\n%s", want, info)
	}

	genDir := filepath.Join(tmp, "gen")
	if err := os.Mkdir(genDir, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, root, gom, "build", "-o", genDir, "examples/module-layout/textkit")
	got := readFile(t, filepath.Join(genDir, "textkit.go"))
	if want := readFile(t, filepath.Join(textkit, "textkit.go")); got != want {
		t.Fatalf("textkit.go is stale; regenerate from the repository root with `gom build examples/module-layout/textkit`")
	}

	gomApp := filepath.Join(example, "gom-app")
	appGenDir := filepath.Join(tmp, "app-gen")
	if err := os.Mkdir(appGenDir, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, gomApp, gom, "build", "-o", appGenDir, "main.gom")
	got = readFile(t, filepath.Join(appGenDir, "main.go"))
	if want := readFile(t, filepath.Join(gomApp, "main.go")); got != want {
		t.Fatalf("gom-app/main.go is stale; regenerate from its module directory with `gom build main.gom`")
	}

	out, _ := run(t, gomApp, gom, "run", "main.gom")
	if out != "hello-gom-modules\n" {
		t.Fatalf("gom consumer stdout = %q", out)
	}

	cliPkg := filepath.Join(example, "cli", "cmd", "slugger")
	cliGenDir := filepath.Join(tmp, "cli-gen")
	if err := os.Mkdir(cliGenDir, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, cliPkg, gom, "build", "-o", cliGenDir, "main.gom")
	got = readFile(t, filepath.Join(cliGenDir, "main.go"))
	if want := readFile(t, filepath.Join(cliPkg, "main.go")); got != want {
		t.Fatalf("cli/cmd/slugger/main.go is stale; regenerate from its package directory with `gom build main.gom`")
	}

	cliDir := filepath.Join(example, "cli")
	binDir := t.TempDir()
	env := append(os.Environ(), "GOBIN="+binDir, "GOWORK=off")
	install := testbin.GoCommand(t, "go", cliDir, env, "./cmd/slugger", "install", "./cmd/slugger")
	if installOut, err := install.CombinedOutput(); err != nil {
		t.Fatalf("go install CLI artifact: %v\n%s", err, installOut)
	}
	installed, err := testbin.Command(filepath.Join(binDir, "slugger")).CombinedOutput()
	if err != nil || string(installed) != "publishable-cli-artifacts\n" {
		t.Fatalf("installed CLI output=%q err=%v", installed, err)
	}

	run(t, filepath.Join(example, "go-app"), "go", "test", "-count=1", "./...")
	run(t, textkit, "go", "test", "-count=1", "./...")
}

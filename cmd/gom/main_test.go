package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string // substring expected in stdout
		wantErr  string // substring expected in stderr
	}{
		{"no args shows usage and fails", nil, 2, "", "Usage:"},
		{"-h shows usage", []string{"-h"}, 0, "Usage:", ""},
		{"--help shows usage", []string{"--help"}, 0, "Usage:", ""},
		{"help shows usage", []string{"help"}, 0, "Usage:", ""},
		{"unknown command fails", []string{"bogus"}, 2, "", `unknown command "bogus"`},
		{"old ide command is not an alias", []string{"ide"}, 2, "", `unknown command "ide"`},
		{"check -h prints its usage", []string{"check", "-h"}, 0, "", "Usage of check"},
		{"check -format typo is a usage error", []string{"check", "-fmt"}, 2, "", "flag provided but not defined"},
		{"missing input file", []string{"check", "no/such/file.gom"}, 2, "", "no such file"},
		{"nonexistent dir", []string{"check", "no/such/dir/"}, 2, "", "no such file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			code := run(tt.args, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("run(%v) exit code = %d, want %d", tt.args, code, tt.wantCode)
			}
			if got := stdout.String(); tt.wantOut != "" && !strings.Contains(got, tt.wantOut) {
				t.Errorf("run(%v) stdout = %q, want substring %q", tt.args, got, tt.wantOut)
			}
			if got := stderr.String(); tt.wantErr != "" && !strings.Contains(got, tt.wantErr) {
				t.Errorf("run(%v) stderr = %q, want substring %q", tt.args, got, tt.wantErr)
			}
		})
	}
}

func TestSubcommandHelpExplainsPositionalArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		cmd  string
		want string
	}{
		{"build", "gom build [flags] [FILE|DIR ...]"},
		{"check", "gom check [flags] [FILE|DIR ...]"},
		{"test", "gom test [flags] [FILE|DIR ...] [-- GO-TEST-FLAGS]"},
		{"run", "gom run [flags] [FILE|DIR ...] [-- ARGS]"},
		{"fmt", "gom fmt [flags] [FILE|DIR ...]"},
		{"fix", "gom fix [flags] [FILE|DIR ...]"},
		{"dump", "gom dump [flags] -phase=PHASE FILE|DIR"},
		{"init", "gom init [flags] [MODULE-PATH]"},
		{"info", "gom info [flags] [paths]"},
		{"list", "gom info <name>"},
		{"explain", "gom explain [flags] [CODE ...]"},
		{"schema", "takes no positional arguments"},
		{"guide", "gom guide"},
		{"version", "gom version"},
		{"inspect", "gom inspect hover --loc FILE:LINE:COL --json"},
	}
	for _, tt := range tests {
		t.Run(tt.cmd, func(t *testing.T) {
			var stdout, stderr strings.Builder
			if code := run([]string{tt.cmd, "-h"}, &stdout, &stderr); code != 0 {
				t.Fatalf("gom %s -h exit code = %d, want 0 (stderr %q)", tt.cmd, code, stderr.String())
			}
			if !strings.Contains(stderr.String(), tt.want) {
				t.Errorf("gom %s -h stderr does not contain %q:\n%s", tt.cmd, tt.want, stderr.String())
			}
		})
	}
}

// TestUsageListsAllSubcommands ensures the usage text stays in sync with
// the subcommands the CLI claims to support.
func TestUsageListsAllSubcommands(t *testing.T) {
	t.Parallel()

	var stdout strings.Builder
	if code := run([]string{"-h"}, &stdout, &strings.Builder{}); code != 0 {
		t.Fatalf("run(-h) exit code = %d, want 0", code)
	}
	for _, c := range []string{"build", "check", "dump", "test", "run", "fmt", "fix", "info", "guide", "init", "list", "explain", "schema", "inspect", "version"} {
		if !strings.Contains(stdout.String(), "\n\t"+c+" ") {
			t.Errorf("usage text does not list subcommand %q", c)
		}
	}
}

// TestVersionPrintsBuildInfoVersion: bug reports and CI cache keys
// need a one-line compiler version without shelling out to
// `go version -m`.
func TestVersionPrintsBuildInfoVersion(t *testing.T) {
	t.Parallel()

	var stdout, stderr strings.Builder
	if code := run([]string{"version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("gom version exit code = %d, stderr=%q", code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), "gom version ") || len(strings.TrimSpace(stdout.String())) == len("gom version") {
		t.Errorf("gom version stdout = %q", stdout.String())
	}
	if stderr.String() != "" {
		t.Errorf("gom version stderr = %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"version", "extra"}, &stdout, &stderr); code != 2 {
		t.Errorf("gom version extra exit code = %d, want 2", code)
	}
}

// TestGomiReportsTheRename ensures the old `gomi` subcommand points
// users at its new name rather than dispatching or reporting an
// unknown command. Every other usage-listed subcommand is
// implemented now, so no "not implemented" dispatch remains.
func TestGomiReportsTheRename(t *testing.T) {
	t.Parallel()

	var stderr strings.Builder
	code := run([]string{"gomi"}, &strings.Builder{}, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), `renamed to "gom info"`) {
		t.Errorf("run(gomi) = exit %d, stderr %q; want the rename notice",
			code, stderr.String())
	}
}

func TestGuideListsPrintsAndCopiesEmbeddedFiles(t *testing.T) {
	t.Parallel()

	code, out, errout := invoke("guide")
	if code != 0 {
		t.Fatalf("gom guide exit %d stderr %q", code, errout)
	}
	for _, want := range []string{
		"gom-agent-guide/SKILL.md",
		"gom-agent-guide/references/go-interop.md",
		"idiomatic-gom/SKILL.md",
		"idiomatic-gom/references/go-boundary.md",
	} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("gom guide list missing %q:\n%s", want, out)
		}
	}

	code, out, errout = invoke("guide", "gom-agent-guide/SKILL.md")
	if code != 0 {
		t.Fatalf("gom guide file exit %d stderr %q", code, errout)
	}
	if !strings.Contains(out, "name: gom-agent-guide") {
		t.Errorf("gom guide print did not emit SKILL.md:\n%s", out)
	}

	dst := filepath.Join(t.TempDir(), "guides")
	code, _, errout = invoke("guide", "-o", dst, "idiomatic-gom/SKILL.md")
	if code != 0 {
		t.Fatalf("gom guide -o exit %d stderr %q", code, errout)
	}
	b, err := os.ReadFile(filepath.Join(dst, "idiomatic-gom", "SKILL.md"))
	if err != nil || !strings.Contains(string(b), "name: idiomatic-gom") {
		t.Errorf("copied guide missing or wrong: %v\n%s", err, b)
	}

	allDir := filepath.Join(t.TempDir(), "all")
	code, _, errout = invoke("guide", "-o", allDir)
	if code != 0 {
		t.Fatalf("gom guide -o all exit %d stderr %q", code, errout)
	}
	for _, rel := range []string{
		"gom-agent-guide/references/go-interop.md",
		"idiomatic-gom/references/go-boundary.md",
	} {
		if _, err := os.Stat(filepath.Join(allDir, filepath.FromSlash(rel))); err != nil {
			t.Errorf("full copy missing %s: %v", rel, err)
		}
	}

	code, _, errout = invoke("guide", "no/such.md")
	if code != 2 || !strings.Contains(errout, "no embedded guide file") {
		t.Errorf("missing file = exit %d stderr %q", code, errout)
	}

	victim := filepath.Join(allDir, "gom-agent-guide", "SKILL.md")
	if err := os.WriteFile(victim, []byte("user edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errout = invoke("guide", "-o", allDir)
	if code != 2 || !strings.Contains(errout, "exists with different contents") {
		t.Errorf("conflicting copy = exit %d stderr %q", code, errout)
	}
	if b, _ := os.ReadFile(victim); string(b) != "user edit" {
		t.Errorf("conflicting destination was overwritten: %q", b)
	}
}

func TestGuideCopyRefusesSymlinkedDestination(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "gom-agent-guide")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	code, _, errout := invoke("guide", "-o", root, "gom-agent-guide/SKILL.md")
	if code != 2 || !strings.Contains(errout, "symlinked directory") {
		t.Fatalf("symlinked copy = exit %d stderr %q", code, errout)
	}
	if _, err := os.Stat(filepath.Join(outside, "SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("write escaped through symlink: %v", err)
	}
}

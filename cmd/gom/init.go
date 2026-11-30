package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const initMainTemplate = `package main

import go "fmt"

fn main () -> Unit = {
  let _ = fmt.Println("hello")
  ()
}
`

var unsafeModuleChars = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// runInit implements `gom init [-dir DIR] [MODULE-PATH]`: create a
// go.mod/main.gom pair for a new project without overwriting either file.
func runInit(args []string, stdout, stderr io.Writer) int {
	return runInitWithRequirement(args, stdout, stderr, toolchainRequirement)
}

func runInitWithRequirement(args []string, stdout, stderr io.Writer, requirement func() (string, string, error)) int {
	return runInitWithWriter(args, stdout, stderr, requirement, writeNewFile)
}

func runInitWithWriter(args []string, stdout, stderr io.Writer, requirement func() (string, string, error), writeFile func(string, []byte) error) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of init:

	gom init [flags] [MODULE-PATH]    initialize go.mod and main.gom in -dir
	                        without overwriting either file. With no module path,
	                        derives example.com/<directory-name>. In an existing
	                        Go module, preserves go.mod and appends the Gom
	                        require/replace entries when needed. Run "gom guide" for
	                        the embedded language guides.

Flags:`)
		fs.PrintDefaults()
	}
	dir := fs.String("dir", ".", "directory to initialize")
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "gom init: usage: gom init [-dir DIR] [MODULE-PATH]")
		return 2
	}
	modulePath := ""
	if fs.NArg() == 1 {
		modulePath = fs.Arg(0)
	} else {
		baseDir := *dir
		if abs, err := filepath.Abs(*dir); err == nil {
			baseDir = abs
		}
		base := filepath.Base(filepath.Clean(baseDir))
		base = strings.Trim(unsafeModuleChars.ReplaceAllString(base, "-"), "-.")
		if base == "" {
			base = "project"
		}
		modulePath = "example.com/" + base
	}
	if modulePath == "" || strings.ContainsAny(modulePath, " \t\n\r") {
		fmt.Fprintf(stderr, "gom init: invalid module path %q\n", modulePath)
		return 2
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		fmt.Fprintf(stderr, "gom init: %v\n", err)
		return 2
	}

	gomodPath := filepath.Join(*dir, "go.mod")
	mainPath := filepath.Join(*dir, "main.gom")
	gomodExists := fileExists(gomodPath)
	mainExists := fileExists(mainPath)
	if gomodExists && mainExists {
		fmt.Fprintf(stderr, "gom init: %s already has go.mod and main.gom\n", *dir)
		return 2
	}
	backups, err := backupInitFiles(gomodPath, filepath.Join(*dir, "go.sum"))
	if err != nil {
		fmt.Fprintf(stderr, "gom init: %v\n", err)
		return 2
	}
	committed := false
	defer func() {
		if !committed {
			restoreInitFiles(backups)
		}
	}()

	gomodCreated := false
	if !gomodExists {
		body, err := moduleFileWithRequirement(modulePath, requirement)
		if err != nil {
			fmt.Fprintf(stderr, "gom init: %v\n", err)
			return 2
		}
		if err := writeFile(gomodPath, body); err != nil {
			fmt.Fprintf(stderr, "gom init: %v\n", err)
			return 2
		}
		gomodCreated = true
	} else {
		if err := ensureGomDependencyWithRequirement(*dir, gomodPath, requirement); err != nil {
			fmt.Fprintf(stderr, "gom init: %v\n", err)
			return 2
		}
	}
	if err := downloadToolchainStandalone(*dir); err != nil {
		fmt.Fprintf(stderr, "gom init: %v\n", err)
		return 2
	}

	mainCreated := false
	if !mainExists {
		if err := writeFile(mainPath, []byte(initMainTemplate)); err != nil {
			fmt.Fprintf(stderr, "gom init: %v\n", err)
			return 2
		}
		mainCreated = true
	}

	committed = true
	if gomodCreated {
		fmt.Fprintf(stdout, "created %s\n", gomodPath)
	} else {
		fmt.Fprintf(stdout, "kept existing %s\n", gomodPath)
	}
	if mainCreated {
		fmt.Fprintf(stdout, "created %s\n", mainPath)
	} else {
		fmt.Fprintf(stdout, "kept existing %s\n", mainPath)
	}
	fmt.Fprintln(stdout, `run "gom guide" for the embedded language guides`)
	return 0
}

// ensureGomDependency makes an existing Go module able to compile generated
// Gom code. The edit is additive: it never rewrites the module line or an
// existing requirement. A replace-only mention is not a dependency, and an
// existing replace is preserved rather than duplicated.
func ensureGomDependencyWithRequirement(dir, gomodPath string, requirement func() (string, string, error)) error {
	b, err := os.ReadFile(gomodPath)
	if err != nil {
		return err
	}
	hasRequire, isGomModule := false, false
	replacements := map[string]bool{}
	inRequireBlock, inReplaceBlock := false, false
	modToken := func(s string) string {
		if unq, err := strconv.Unquote(s); err == nil {
			return unq
		}
		return s
	}
	markReplace := func(f []string, offset int) {
		if len(f) > offset && modToken(f[offset]) == "github.com/podhmo/gom" {
			version := ""
			if len(f) > offset+1 && f[offset+1] != "=>" {
				version = modToken(f[offset+1])
			}
			replacements[version] = true
		}
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		line, _, _ = strings.Cut(line, "//")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if f[0] == ")" {
			inRequireBlock, inReplaceBlock = false, false
			continue
		}
		if inRequireBlock {
			if modToken(f[0]) == "github.com/podhmo/gom" {
				hasRequire = true
			}
			continue
		}
		if inReplaceBlock {
			markReplace(f, 0)
			continue
		}
		if f[0] == "require" && len(f) >= 2 && f[1] == "(" {
			inRequireBlock = true
			continue
		}
		if f[0] == "replace" && len(f) >= 2 && f[1] == "(" {
			inReplaceBlock = true
			continue
		}
		if len(f) >= 2 && f[0] == "module" {
			isGomModule = modToken(f[1]) == "github.com/podhmo/gom"
		}
		if len(f) >= 2 && f[0] == "require" && modToken(f[1]) == "github.com/podhmo/gom" {
			hasRequire = true
		}
		if len(f) >= 2 && f[0] == "replace" {
			markReplace(f, 1)
		}
	}
	if hasRequire || isGomModule {
		return nil
	}
	req, rep, err := requirement()
	if err != nil {
		return err
	}
	var out strings.Builder
	out.Write(b)
	if len(b) > 0 && b[len(b)-1] != '\n' {
		out.WriteByte('\n')
	}
	fmt.Fprintf(&out, "\nrequire %s\n", req)
	reqVersion := ""
	if parts := strings.Fields(req); len(parts) == 2 {
		reqVersion = parts[1]
	}
	if rep != "" && !replacements[""] && !replacements[reqVersion] {
		fmt.Fprintf(&out, "\nreplace %s\n", rep)
	}
	return os.WriteFile(gomodPath, []byte(out.String()), 0o644)
}

type initFileBackup struct {
	path    string
	body    []byte
	existed bool
}

func backupInitFiles(paths ...string) ([]initFileBackup, error) {
	backups := make([]initFileBackup, 0, len(paths))
	for _, path := range paths {
		if _, err := os.Lstat(path); err != nil {
			if os.IsNotExist(err) {
				backups = append(backups, initFileBackup{path: path})
				continue
			}
			return nil, err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		backups = append(backups, initFileBackup{path: path, body: body, existed: true})
	}
	return backups, nil
}

func restoreInitFiles(backups []initFileBackup) {
	for i := len(backups) - 1; i >= 0; i-- {
		b := backups[i]
		if b.existed {
			_ = os.WriteFile(b.path, b.body, 0o644)
		} else {
			_ = os.Remove(b.path)
		}
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func writeNewFile(path string, body []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(body); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

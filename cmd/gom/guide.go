package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	gomskills "github.com/podhmo/gom/skills"
)

func guideFiles() ([]string, error) {
	var files []string
	err := fs.WalkDir(gomskills.GuideFS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func cleanGuidePath(arg string) (string, bool) {
	p := path.Clean(strings.TrimPrefix(strings.ReplaceAll(arg, "\\", "/"), "/"))
	if p == "." || p == ".." || strings.HasPrefix(p, "../") {
		return "", false
	}
	return p, true
}

func guideDestination(root, rel string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	cur := abs
	parts := strings.Split(filepath.ToSlash(filepath.Dir(rel)), "/")
	for _, part := range parts {
		if part == "." || part == "" {
			continue
		}
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				break
			}
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("refusing to write through symlinked directory %s", cur)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("%s exists and is not a directory", cur)
		}
	}
	return filepath.Join(abs, rel), nil
}

func writeGuideFile(dst string, data []byte) error {
	if info, err := os.Lstat(dst); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to overwrite symlink %s", dst)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	old, err := os.ReadFile(dst)
	if err == nil {
		if bytes.Equal(old, data) {
			return nil
		}
		return fmt.Errorf("%s exists with different contents", dst)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read existing %s: %w", dst, err)
	}
	return os.WriteFile(dst, data, 0o644)
}

// runGuide implements `gom guide`: inspect or copy the guide snapshot
// embedded in this exact toolchain binary.
func runGuide(args []string, stdout, stderr io.Writer) int {
	fsflags := flag.NewFlagSet("guide", flag.ContinueOnError)
	fsflags.SetOutput(stderr)
	outDir := fsflags.String("o", "", "copy guide files into DIR instead of printing")
	fsflags.Usage = func() {
		fmt.Fprintln(stderr, `Usage of guide:

	gom guide                  list embedded guide files
	gom guide FILE             print one embedded guide file
	gom guide -o DIR [FILE]    copy all files, or FILE, into DIR

The files are the gom-agent-guide and idiomatic-gom SKILL.md/references
embedded in this exact gom binary, so they work offline and match the
installed toolchain version.

Flags:`)
		fsflags.PrintDefaults()
	}
	if err := fsflags.Parse(args); err != nil {
		return flagError(err)
	}
	if fsflags.NArg() > 1 {
		fsflags.Usage()
		return 2
	}
	files, err := guideFiles()
	if err != nil {
		fmt.Fprintf(stderr, "gom guide: %v\n", err)
		return 2
	}
	selected := files
	if fsflags.NArg() == 1 {
		p, ok := cleanGuidePath(fsflags.Arg(0))
		if !ok {
			fmt.Fprintf(stderr, "gom guide: invalid file path %q\n", fsflags.Arg(0))
			return 2
		}
		selected = nil
		for _, f := range files {
			if f == p {
				selected = []string{f}
				break
			}
		}
		if len(selected) == 0 {
			fmt.Fprintf(stderr, "gom guide: no embedded guide file %q\n", p)
			return 2
		}
	}
	if *outDir == "" {
		if fsflags.NArg() == 0 {
			for _, f := range selected {
				fmt.Fprintln(stdout, f)
			}
			return 0
		}
		b, err := fs.ReadFile(gomskills.GuideFS, selected[0])
		if err != nil {
			fmt.Fprintf(stderr, "gom guide: %v\n", err)
			return 2
		}
		_, _ = stdout.Write(b)
		return 0
	}
	for _, f := range selected {
		b, err := fs.ReadFile(gomskills.GuideFS, f)
		if err != nil {
			fmt.Fprintf(stderr, "gom guide: %v\n", err)
			return 2
		}
		dst, err := guideDestination(*outDir, filepath.FromSlash(f))
		if err != nil {
			fmt.Fprintf(stderr, "gom guide: %v\n", err)
			return 2
		}
		if err := writeGuideFile(dst, b); err != nil {
			fmt.Fprintf(stderr, "gom guide: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, dst)
	}
	return 0
}

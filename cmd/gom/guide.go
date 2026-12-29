package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

func guideRoot(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	return abs, nil
}

func guideDestination(root, rel string) (string, error) {
	abs, err := guideRoot(root)
	if err != nil {
		return "", err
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

const guideManifestName = ".gom-guide-manifest.json"

type guideManifestEntry struct {
	SHA256 string `json:"sha256"`
}

type guideManifest struct {
	Version int                           `json:"version"`
	Files   map[string]guideManifestEntry `json:"files"`
}

func newGuideManifest() *guideManifest {
	return &guideManifest{Version: 1, Files: map[string]guideManifestEntry{}}
}

func guideHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func loadGuideManifest(root string) (*guideManifest, bool, error) {
	abs, err := guideRoot(root)
	if err != nil {
		return nil, false, err
	}
	p := filepath.Join(abs, guideManifestName)
	if info, err := os.Lstat(p); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, false, fmt.Errorf("refusing to read symlinked generated-copy manifest %s", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return newGuideManifest(), false, nil
		}
		return nil, false, fmt.Errorf("read generated-copy manifest %s: %w", p, err)
	}
	var m guideManifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, false, fmt.Errorf("parse generated-copy manifest %s: %w", p, err)
	}
	if m.Version != 1 {
		return nil, false, fmt.Errorf("generated-copy manifest %s has unsupported version %d", p, m.Version)
	}
	if m.Files == nil {
		m.Files = map[string]guideManifestEntry{}
	}
	return &m, true, nil
}

func writeGuideManifest(root string, m *guideManifest) error {
	abs, err := guideRoot(root)
	if err != nil {
		return err
	}
	p := filepath.Join(abs, guideManifestName)
	if info, err := os.Lstat(p); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to overwrite symlinked generated-copy manifest %s", p)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	m.Version = 1
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(p, b, 0o644)
}

func writeGuideFile(dst string, data []byte, overwrite bool) error {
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
		if !overwrite {
			return fmt.Errorf("%s exists with different contents", dst)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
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
	update := fsflags.Bool("update", false, "update existing files confirmed by the generated-copy manifest")
	adopt := fsflags.Bool("adopt", false, "with --update, adopt pre-manifest copies as generated copies")
	fsflags.Usage = func() {
		fmt.Fprintln(stderr, `Usage of guide:

	gom guide                  list embedded guide files
	gom guide FILE             print one embedded guide file
	gom guide -o DIR [FILE]    copy all files, or FILE, into DIR
	gom guide -o DIR --update [FILE]
	                             update generated copies confirmed by manifest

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
	if *adopt && !*update {
		fmt.Fprintln(stderr, "gom guide: --adopt requires --update")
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
	manifest, manifestExists, err := loadGuideManifest(*outDir)
	if err != nil {
		fmt.Fprintf(stderr, "gom guide: %v\n", err)
		return 2
	}
	type copyPlan struct {
		rel  string
		dst  string
		data []byte
	}
	plans := make([]copyPlan, 0, len(selected))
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
		if info, err := os.Lstat(dst); err == nil && info.Mode()&os.ModeSymlink != 0 {
			fmt.Fprintf(stderr, "gom guide: refusing to overwrite symlink %s\n", dst)
			return 2
		}
		old, err := os.ReadFile(dst)
		if err == nil && !bytes.Equal(old, b) {
			if !*update {
				fmt.Fprintf(stderr, "gom guide: %s exists with different contents\n", dst)
				return 2
			}
			entry, ok := manifest.Files[f]
			if !*adopt && (!manifestExists || !ok || entry.SHA256 != guideHash(old)) {
				fmt.Fprintf(stderr, "gom guide: %s exists with different contents and does not match the generated-copy manifest (use --update --adopt only for a pre-manifest generated copy)\n", dst)
				return 2
			}
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(stderr, "gom guide: read existing %s: %v\n", dst, err)
			return 2
		}
		plans = append(plans, copyPlan{rel: f, dst: dst, data: b})
	}
	for _, p := range plans {
		if err := writeGuideFile(p.dst, p.data, *update); err != nil {
			fmt.Fprintf(stderr, "gom guide: %v\n", err)
			return 2
		}
		manifest.Files[p.rel] = guideManifestEntry{SHA256: guideHash(p.data)}
		fmt.Fprintln(stdout, p.dst)
	}
	if err := writeGuideManifest(*outDir, manifest); err != nil {
		fmt.Fprintf(stderr, "gom guide: %v\n", err)
		return 2
	}
	return 0
}

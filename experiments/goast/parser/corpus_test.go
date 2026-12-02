package parser

import (
	stdast "go/ast"
	"go/build"
	stdparser "go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func clearGoVersion(f *stdast.File) {
	if f != nil {
		f.GoVersion = ""
	}
}

func TestParserOracleRealGoCorpus(t *testing.T) {
	goroot := build.Default.GOROOT
	if goroot == "" {
		t.Skip("GOROOT is unavailable")
	}
	for _, pkg := range []string{"go/ast", "go/parser", "go/scanner", "go/token"} {
		dir := filepath.Join(goroot, "src", filepath.FromSlash(pkg))
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			info, err := entry.Info()
			if err != nil || info.Size() > 100*1024 {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			src := string(data)
			t.Run(filepath.ToSlash(strings.TrimPrefix(path, goroot+string(filepath.Separator))), func(t *testing.T) {
				fset := token.NewFileSet()
				want, stdErr := stdparser.ParseFile(fset, "input.go", src, stdparser.SkipObjectResolution|stdparser.ParseComments)
				if stdErr != nil {
					t.Skipf("intentionally invalid corpus fixture: %v", stdErr)
				}
				got, nerr, err := parseGomFileWithErrors(src)
				if err != nil {
					t.Fatal(err)
				}
				if nerr != 0 {
					t.Fatalf("gom parser reported %d errors", nerr)
				}
				clearGoVersion(got)
				clearGoVersion(want)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("file mismatch:\ngot  %#v\nwant %#v", got, want)
				}
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

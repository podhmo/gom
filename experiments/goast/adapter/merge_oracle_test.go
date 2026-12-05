//lint:file-ignore SA1019 The deprecated merge API is the oracle under test.
package adapter

import (
	"fmt"
	"testing"

	gomast "github.com/podhmo/gom/experiments/goast/ast"
	stdast "go/ast"
	"go/parser"
	"go/token"
)

const mergeOracleSourceA = `// Package fixture first doc.
package fixture

import (
	"fmt"
	"os"
)

// F documents the first declaration.
func F() { fmt.Println(os.Args) }

func A() {}

var X = 1
`

const mergeOracleSourceB = `// Package fixture second doc.
package fixture

import (
	"fmt"
	"strings"
)

func F() { fmt.Println(strings.Builder{}) }

func B() {}

var Y = 2
`

func parseMergeOracleSource(t *testing.T, fset *token.FileSet, filename, source string) *stdast.File {
	t.Helper()
	file, err := parser.ParseFile(fset, filename, source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func TestMergePackageFilesMatchesGoOracle(t *testing.T) {
	for mode := 0; mode < 8; mode++ {
		mode := mode
		t.Run(fmt.Sprintf("mode%d", mode), func(t *testing.T) {
			fset := token.NewFileSet()
			fileA := parseMergeOracleSource(t, fset, "a.go", mergeOracleSourceA)
			fileB := parseMergeOracleSource(t, fset, "b.go", mergeOracleSourceB)

			corePkg := &gomast.Package{
				Name: "fixture",
				Files: map[string]*gomast.File{
					"a.go": coreFileFromStd(t, fileA),
					"b.go": coreFileFromStd(t, fileB),
				},
			}
			options := gomast.MergeOptions{
				FilterFuncDuplicates:       mode&1 != 0,
				FilterUnassociatedComments: mode&2 != 0,
				FilterImportDuplicates:     mode&4 != 0,
			}
			gotCore := gomast.MergePackageFiles(corePkg, options)
			got, err := ToGoNode(gomast.Node_NodeFile{V0: gotCore})
			if err != nil {
				t.Fatal(err)
			}

			stdPkg := &stdast.Package{
				Name: "fixture",
				Files: map[string]*stdast.File{
					"a.go": fileA,
					"b.go": fileB,
				},
			}
			want := stdast.MergePackageFiles(stdPkg, stdast.MergeMode(mode))
			assertPreorderKeysEqual(t, stdPreorderKeys(got), stdPreorderKeys(want))
			assertPreorderKeysEqual(t, stdPreorderEndKeys(got), stdPreorderEndKeys(want))
			assertRoundTripPreservesSyntax(t, got, want)
		})
	}
}

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/surface"
)

// runSurface implements `gom surface [flags] [FILE|DIR]` — the
// compiler-owned structured inventory of one package's generated Go
// surface. stdout is reserved for the deterministic JSON artifact;
// diagnostics, when any exist, go to stderr like `gom dump`.
func runSurface(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("surface", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of surface:

	gom surface [flags] FILE|DIR    print the package's structured generated-Go surface inventory as JSON
	                          a file input expands to its direct package siblings;
	                          no arguments means the current directory

Flags:`)
		fs.PrintDefaults()
	}
	format := reportFormatFlag(fs)
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	warnInvalidReportFormatEnv(fs, stderr, fs.Name())
	if err := checkFormat(*format); err != nil {
		fmt.Fprintf(stderr, "gom surface: %v\n", err)
		return diag.ExitInternal
	}
	if len(fs.Args()) > 1 {
		fmt.Fprintln(stderr, "gom surface: exactly one FILE or DIR is required")
		return diag.ExitInternal
	}
	inPaths, err := expandInputs(fs.Args(), false)
	if err != nil {
		fmt.Fprintf(stderr, "gom surface: %v\n", err)
		return diag.ExitInternal
	}
	inPaths, err = expandPackageSiblingInputs(inPaths)
	if err != nil {
		fmt.Fprintf(stderr, "gom surface: %v\n", err)
		return diag.ExitInternal
	}
	inputs, err := readInputs(inPaths)
	if err != nil {
		fmt.Fprintf(stderr, "gom surface: %v\n", err)
		return diag.ExitInternal
	}

	rep := diag.Report{Files: inputNames(inputs)}
	srcs := map[string][]byte{}
	for _, in := range inputs {
		noteInputSource(srcs, in)
	}
	results, gomi, err := compileInputs(inputs, false, nil, "", nil)
	if err != nil {
		fmt.Fprintf(stderr, "gom surface: %v\n", err)
		return diag.ExitInternal
	}
	for _, r := range results {
		rep.Diagnostics = append(rep.Diagnostics, r.Diagnostics...)
	}
	checkInterfaces(inputs, results, &rep, srcs, nil, gomi)
	if len(rep.Diagnostics) > 0 {
		if err := emitReport(stderr, *format, rep, srcs, gomi); err != nil {
			fmt.Fprintf(stderr, "gom surface: %v\n", err)
			return diag.ExitInternal
		}
	}
	if rep.ExitCode() != 0 {
		return rep.ExitCode()
	}

	pkg := ""
	dir := ""
	var prod []*build.Result
	for i, r := range results {
		if r == nil || r.Typed == nil || r.Typed.TestOnly {
			continue
		}
		if pkg == "" {
			pkg = r.Typed.Package
			dir = filepath.Dir(inputs[i].path)
		} else if r.Typed.Package != pkg {
			fmt.Fprintf(stderr, "gom surface: inputs do not form one package\n")
			return diag.ExitInternal
		}
		prod = append(prod, r)
	}
	if pkg == "" {
		fmt.Fprintln(stderr, "gom surface: no production package input reached the typed AST")
		return diag.ExitInternal
	}

	var facts surface.Facts
	if pkg != "main" {
		gomiPath := filepath.Join(dir, pkg+".gomi")
		if src, ok := gomi.load(gomiPath); ok {
			facts = surface.FactsFromGOMI(src)
		} else if src, err := os.ReadFile(gomiPath); err == nil {
			facts = surface.FactsFromGOMI(src)
		}
	}
	inv, err := surface.Build(prod, facts)
	if err != nil {
		fmt.Fprintf(stderr, "gom surface: %v\n", err)
		return diag.ExitInternal
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(inv); err != nil {
		fmt.Fprintf(stderr, "gom surface: %v\n", err)
		return diag.ExitInternal
	}
	return 0
}

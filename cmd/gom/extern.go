package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/externaudit"
)

// runExtern implements the `gom extern` command family. The audit
// subcommand is intentionally outside `gom check`: it reviews handwritten
// Go backing implementations against a project-local registry rather than
// type-checking one compilation unit.
func runExtern(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		fmt.Fprintln(stderr, `Usage of extern:

	gom extern audit [flags] [DIR]    audit noescape extern callback backing implementations as JSON

Run "gom extern audit -h" for command-specific help.`)
		return 0
	}
	if len(args) == 0 || args[0] != "audit" {
		fmt.Fprintln(stderr, `Usage of extern:

	gom extern audit [flags] [DIR]    audit noescape extern callback backing implementations as JSON

Run "gom extern audit -h" for command-specific help.`)
		return diag.ExitInternal
	}
	return runExternAudit(args[1:], stdout, stderr)
}

func runExternAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("extern audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of extern audit:

	gom extern audit [flags] [DIR]    audit noescape extern callback backing implementations as JSON
	                          no DIR means the current directory;
	                          the default registry is DIR/extern-callback-audit.txt

Flags:`)
		fs.PrintDefaults()
	}
	registryFlag := fs.String("registry", "", "extern callback audit registry (default DIR/extern-callback-audit.txt)")
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	if len(fs.Args()) > 1 {
		fmt.Fprintln(stderr, "gom extern audit: at most one DIR is accepted")
		return diag.ExitInternal
	}
	root := "."
	if len(fs.Args()) == 1 {
		root = fs.Args()[0]
	}
	registryPath := *registryFlag
	if registryPath == "" {
		registryPath = filepath.Join(root, "extern-callback-audit.txt")
	}
	doc, err := externaudit.Audit(root, registryPath, true)
	if err != nil {
		fmt.Fprintf(stderr, "gom extern audit: %v\n", err)
		return diag.ExitInternal
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		fmt.Fprintf(stderr, "gom extern audit: %v\n", err)
		return diag.ExitInternal
	}
	if !doc.OK {
		fmt.Fprintf(stderr, "gom extern audit: %d problem(s); see the JSON problems field\n", len(doc.Problems))
		return diag.ExitError
	}
	return 0
}

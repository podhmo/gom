package main

import (
	"flag"
	"fmt"
	"io"
	"runtime/debug"
)

// buildInfoVersion is the small version surface `gom version` exposes.
// The main module version is enough for released, module-proxy-installed
// binaries; source-checkout builds carry "(devel)" or an unpublished VCS
// pseudo-version there, and detailed VCS stamps remain the job of
// `go version -m`.
func buildInfoVersion(bi *debug.BuildInfo, ok bool) string {
	if !ok || bi.Main.Version == "" {
		return "(unknown)"
	}
	return bi.Main.Version
}

// runVersion implements `gom version`: print the compiler binary's main
// module version as one line. This is deliberately not a message stream —
// it is shell/CI scaffolding like `gom list`, not a compile report.
func runVersion(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of version:

	gom version    print the compiler binary's module version

The version comes from the binary's Go build info. A module-proxy-installed
binary prints its release version (for example v0.1.0). A binary built from
a source checkout prints (devel) or an unpublished VCS pseudo-version; use
"go version -m BINARY" for the VCS revision and other build settings.`)
	}
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	bi, ok := debug.ReadBuildInfo()
	fmt.Fprintf(stdout, "gom version %s\n", buildInfoVersion(bi, ok))
	return 0
}

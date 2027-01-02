// Command gom is the CLI of the Gom compiler, which transpiles Gom
// sources to Go.
//
// build, check, dump, test, run, fmt, fix, info, explain, schema,
// list, inspect, surface, extern, and version are implemented; `gomi` reports its rename to `info`
// (docs/design.md section 3). The command stays a thin layer over
// internal/build, internal/format and internal/diag: cli.go holds
// flag parsing, file walking, and message-stream emission;
// tooling.go holds the fix/explain/schema bodies.
package main

import (
	"fmt"
	"io"
	"os"
)

// usage is printed when gom is invoked without a valid subcommand.
const usage = `gom is the compiler for Gom, a statically typed functional language
that transpiles to readable Go.

Usage:

	gom <command> [arguments]

The commands are:

	build     compile .gom files and emit .go
	check     type-check without emitting code
	dump      print a compiler phase's IR (developer tool)
	test      run tests written in .gom files
	run       build a package main and execute it
	fmt       format .gom files
	fix       apply the fixes diagnostics mark safe
	info      generate or update .gomi interface drafts
	guide     print or copy the embedded language guides
	init      initialize go.mod and main.gom templates
	list      print the importable stdlib package names
	explain   explain error codes and language concepts
	schema    print the JSON Schema of the message format
	inspect   inspect one exact source position (hover/peek-def)
	surface   print or diff the structured generated-Go surface inventory
	extern    audit extern backing implementation contracts
	version   print the compiler binary version

Run "gom <command> -h" for command-specific help.

Discover the toolchain with the binary itself: "gom explain" lists every
error code with example programs and searches language concept cards,
"gom list" prints the importable stdlib package names, "gom info <name>" prints a package's interface, and
"gom inspect" reports the type and definition at one exact source position.
"gom guide" prints or copies the embedded language guides.
`

// run executes the CLI with the given arguments (excluding the program
// name) and returns the process exit code. Output goes to stdout and
// stderr so tests can capture it.
//
// Exit codes follow spec section 12: 0 for success, 1 when the source
// had error diagnostics, 2 for usage errors, unreadable inputs, and
// internal failures.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "build":
		return runBuild(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "dump":
		return runDump(args[1:], stdout, stderr)
	case "fmt":
		return runFmt(args[1:], stdout, stderr)
	case "fix":
		return runFix(args[1:], stdout, stderr)
	case "info":
		return runInfo(args[1:], stdout, stderr)
	case "guide":
		return runGuide(args[1:], stdout, stderr)
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "list":
		return runList(args[1:], stdout, stderr)
	case "explain":
		return runExplain(args[1:], stdout, stderr)
	case "schema":
		return runSchema(args[1:], stdout, stderr)
	case "inspect":
		return runInspect(args[1:], stdout, stderr)
	case "surface":
		return runSurface(args[1:], stdout, stderr)
	case "extern":
		return runExtern(args[1:], stdout, stderr)
	case "version":
		return runVersion(args[1:], stdout, stderr)
	case "test":
		return runTest(args[1:], stdout, stderr)
	case "run":
		return runGomRun(args[1:], stdout, stderr)
	case "gomi":
		fmt.Fprintln(stderr, `gom gomi: the command was renamed to "gom info"`)
		return 2
	}

	fmt.Fprintf(stderr, "gom: unknown command %q\n\n", args[0])
	fmt.Fprint(stderr, usage)
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/podhmo/gom/internal/externaudit"
)

func main() {
	registryPath := flag.String("registry", "scripts/extern-callback-audit.txt", "extern callback audit registry")
	root := flag.String("root", "stdlib", "directory containing Gom packages to scan")
	flag.Parse()

	doc, err := externaudit.Audit(*root, *registryPath, false)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, tg := range doc.Targets {
		var parts []string
		for _, sig := range tg.Signals {
			part := sig.Kind
			if sig.Detail != "" {
				part += ":" + sig.Detail
			}
			part += "(" + sig.Status + ")"
			parts = append(parts, part)
		}
		if len(parts) == 0 {
			parts = append(parts, "none")
		}
		fmt.Printf("%s\t%s\t%d\t%s\t%s\t%s\n", tg.Dir, tg.Name, tg.Index, tg.Backing, strings.Join(parts, ","), tg.TargetReason)
	}
	if len(doc.Problems) != 0 {
		fmt.Fprintln(os.Stderr, "extern callback audit registry is out of sync:")
		for _, p := range doc.Problems {
			fmt.Fprintln(os.Stderr, "  "+p)
		}
		fmt.Fprintln(os.Stderr, "register reviewed signals in scripts/extern-callback-audit.txt, or remove stale entries")
		os.Exit(1)
	}
}

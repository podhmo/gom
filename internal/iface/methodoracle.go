package iface

import "strings"

// ScanOracleOnly collects the member names of `//gom:oracle-only
// <name>` directives attached to .gomi declarations. The directive is
// meaningful only on an `@method` declaration: the member keeps its
// receiver method contract while losing package-level function
// visibility. Unknown or non-method members are ignored by the
// importer, as with other comment directives.
func ScanOracleOnly(src []byte) []string {
	var names []string
	for _, pair := range attachedDirectivePairs(src, "//gom:oracle-only ") {
		if pair.target != "@method" && !strings.HasPrefix(pair.target, "@method(") {
			continue
		}
		fields := strings.Fields(strings.TrimPrefix(pair.text, "//gom:oracle-only "))
		if len(fields) != 1 {
			continue
		}
		names = append(names, fields[0])
	}
	return names
}

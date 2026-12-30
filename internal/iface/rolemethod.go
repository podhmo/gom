package iface

import (
	"strings"

	"github.com/podhmo/gom/internal/syntax"
)

// ScanRoleMethod collects `//gom:role-method <name> [note]` directives
// attached to .gomi declarations as name → note. The directive is
// meaningful only on an `@method` declaration: the member keeps its
// receiver method contract while losing package-level function
// visibility. The first payload field is the Gom function name and acts
// as a staleness guard. Any remaining text is human documentation — for
// example `as fmt.Stringer or a similar role` — and is not
// resolved or enforced.
// Unknown, mismatched, or non-method members are ignored by the importer,
// as with other comment directives.
func ScanRoleMethod(src []byte) map[string]string {
	targets := roleMethodTargets(src)
	var out map[string]string
	for _, pair := range attachedDirectivePairs(src, "//gom:role-method ") {
		if pair.target != "@method" && !strings.HasPrefix(pair.target, "@method(") {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(pair.text, "//gom:role-method "))
		if rest == "" {
			continue
		}
		name := rest
		note := ""
		if i := strings.IndexAny(rest, " \t"); i >= 0 {
			name = rest[:i]
			note = strings.TrimSpace(rest[i+1:])
		}
		if name == "" || targets[pair.targetOffset] != name {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		out[name] = note
	}
	return out
}

func roleMethodTargets(src []byte) map[int]string {
	f, _ := syntax.ParseInterface(src, "<gom-role-method>.gomi")
	if f == nil {
		return nil
	}
	var out map[int]string
	for _, decl := range f.Decls {
		fn, ok := decl.(*syntax.FnDecl)
		if !ok || !fn.Method || fn.Name == nil {
			continue
		}
		if out == nil {
			out = map[int]string{}
		}
		out[fn.AttrSp.Start] = fn.Name.Name
	}
	return out
}

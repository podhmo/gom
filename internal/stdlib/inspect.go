package stdlib

import (
	"fmt"
	"sort"
	"strings"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/types"
)

// CompilerRegisteredModuleNames returns the module names that have at
// least one compiler-registered member. Capitalization distinguishes
// these synthetic inspections from the lowercase stdlib short names
// whose exact .gomi artifacts `gom info` already prints.
func CompilerRegisteredModuleNames() []string {
	e, err := load()
	if err != nil {
		panic("internal/stdlib: " + err.Error())
	}
	var names []string
	for module, table := range e.modules {
		for _, sym := range table {
			if sym.IsGo {
				names = append(names, module)
				break
			}
		}
	}
	sort.Strings(names)
	return names
}

// RenderCompilerRegisteredModule renders the compiler-owned members of
// one module as inspection text. The output is deliberately synthetic:
// constraints, backing Go symbols, and boundary facts are annotations
// and the result is not a valid .gomi seed. For modules that also have
// a .gomi (List/Option/Result), only the members the compiler added to
// that interface surface appear here; the exact .gomi remains the
// inventory for its ordinary members.
func RenderCompilerRegisteredModule(module string) (string, bool) {
	e, err := load()
	if err != nil {
		panic("internal/stdlib: " + err.Error())
	}
	table, ok := e.modules[module]
	if !ok {
		return "", false
	}
	names := make([]string, 0, len(table))
	for name, sym := range table {
		if sym.IsGo {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "", false
	}
	sort.Strings(names)

	var b strings.Builder
	fmt.Fprintf(&b, "// synthetic compiler-registered member inspection for %s.\n", module)
	b.WriteString("// Read-only output, not a valid .gomi seed; do not use it as interface input.\n")
	b.WriteString("// Type constraints and backing Go symbols are compiler annotations, not .gomi syntax.\n")
	for _, name := range names {
		sym := table[name]
		sig := e.sigs[sym]
		b.WriteByte('\n')
		fmt.Fprintf(&b, "// backing: %s.%s\n", sym.Package, sym.Name)
		fmt.Fprintf(&b, "fn %s%s %s\n", name, renderTypeParams(sig), renderCallable(sig))
	}
	return b.String(), true
}

func renderTypeParams(sig check.Signature) string {
	if len(sig.TypeParams) == 0 {
		return ""
	}
	parts := make([]string, 0, len(sig.TypeParams))
	for i, v := range sig.TypeParams {
		constraint := "any"
		if i < len(sig.GoConstraints) {
			constraint = renderConstraint(sig.GoConstraints[i])
		}
		parts = append(parts, v.String()+" "+constraint)
	}
	return " [" + strings.Join(parts, ", ") + "]"
}

func renderConstraint(c check.GoConstraint) string {
	switch c.Kind {
	case check.GoConstraintAny:
		return "any"
	case check.GoConstraintComparable:
		return "comparable"
	case check.GoConstraintSlice, check.GoConstraintMap, check.GoConstraintUnion:
		if c.Desc != "" {
			return c.Desc
		}
		return fmt.Sprintf("go-constraint-%d", c.Kind)
	default:
		panic("unreachable")
	}
}

func renderCallable(sig check.Signature) string {
	f, ok := sig.Type.(*types.Func)
	if !ok {
		return sig.Type.String()
	}
	if len(f.Params) == 0 {
		return "() -> " + f.Ret.String()
	}
	var b strings.Builder
	for i, p := range f.Params {
		if i > 0 {
			b.WriteByte(' ')
		}
		name := fmt.Sprintf("p%d", i)
		if p.Label != "" {
			name = "~" + p.Label
		}
		fmt.Fprintf(&b, "(%s: %s)", name, p.Type.String())
	}
	fmt.Fprintf(&b, " -> %s", f.Ret.String())
	return b.String()
}

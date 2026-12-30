package stdlib

import (
	"fmt"
	"sort"
	"strings"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/types"
)

// CompilerRegisteredModuleNames returns the module names that have at
// least one compiler-registered member, plus the Go intrinsic names
// that have no hand-written backing functions. Capitalization
// distinguishes these synthetic inspections from the lowercase stdlib
// short names whose exact .gomi artifacts `gom info` already prints.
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
	names = append(names, goIntrinsicInspectionNames()...)
	sort.Strings(names)
	return names
}

func goIntrinsicInspectionNames() []string {
	names := []string{"Go"}
	for n := 0; n <= types.GoFuncMaxArity; n++ {
		names = append(names,
			fmt.Sprintf("Go.Func%d", n),
			fmt.Sprintf("Go.func%d", n),
			fmt.Sprintf("Go.fn%d", n))
	}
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
	if text, ok := renderGoIntrinsicInspection(module); ok {
		return text, true
	}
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

type inspectionRow struct {
	kind    string
	name    string
	summary string
}

func renderGoIntrinsicInspection(module string) (string, bool) {
	if module == "Go" {
		return renderGoNamespaceInspection(), true
	}
	for n := 0; n <= types.GoFuncMaxArity; n++ {
		switch module {
		case fmt.Sprintf("Go.Func%d", n):
			return renderGoFuncTypeInspection(n), true
		case fmt.Sprintf("Go.func%d", n):
			return renderGoFuncAdapterInspection(n), true
		case fmt.Sprintf("Go.fn%d", n):
			return renderGoFnAdapterInspection(n), true
		}
	}
	return "", false
}

func renderGoNamespaceInspection() string {
	rows := []inspectionRow{
		{kind: "namespace", name: "Go", summary: "compiler-owned Go interop namespace"},
		{kind: "type", name: "Any", summary: "opaque Go any"},
		{kind: "type", name: "Int", summary: "raw Go int boundary scalar"},
		{kind: "type", name: "Map", summary: "raw Go map type; operations: gom info Go.Map"},
		{kind: "type", name: "Slice", summary: "raw Go slice type; operations: gom info Go.Slice"},
		{kind: "special", name: "conv", summary: "explicit conversion form `Go.conv e : T`"},
		{kind: "special", name: "nil", summary: "universal nil literal form `Go.nil ()`"},
		{kind: "special", name: "try_as", summary: "comma-ok assertion form `Go.try_as x : Option T`"},
	}
	for n := 0; n <= types.GoFuncMaxArity; n++ {
		funcName := fmt.Sprintf("Func%d", n)
		adapterName := fmt.Sprintf("func%d", n)
		reverseName := fmt.Sprintf("fn%d", n)
		rows = append(rows,
			inspectionRow{kind: "type", name: funcName, summary: fmt.Sprintf("raw Go func type constructor; details: gom info Go.%s", funcName)},
			inspectionRow{kind: "adapter", name: adapterName, summary: fmt.Sprintf("Gom-to-Go function adapter; details: gom info Go.%s", adapterName)},
			inspectionRow{kind: "adapter", name: reverseName, summary: fmt.Sprintf("Go-to-Gom function adapter; details: gom info Go.%s", reverseName)})
	}
	return renderGoRows("namespace", "Go", rows)
}

func renderGoFuncTypeInspection(n int) string {
	name := fmt.Sprintf("Func%d", n)
	paramWord := "arguments"
	if n == 1 {
		paramWord = "argument"
	}
	rows := []inspectionRow{
		{kind: "type", name: name, summary: "raw Go func type constructor"},
		{kind: "property", name: "parameters", summary: fmt.Sprintf("%d raw Go-view type %s", n, paramWord)},
		{kind: "property", name: "results", summary: "0..8 raw Go-view type arguments"},
		{kind: "property", name: "use", summary: "type position only; values are not directly applicable in Gom"},
		{kind: "relation", name: "adapters", summary: fmt.Sprintf("Go.func%d (Gom to Go), Go.fn%d (Go to Gom)", n, n)},
		{kind: "reference", name: "spec", summary: "docs/spec.md section 8.8"},
	}
	return renderGoRows("member", "Go."+name, rows)
}

func renderGoFuncAdapterInspection(n int) string {
	name := fmt.Sprintf("func%d", n)
	paramWord := "parameter"
	if n != 1 {
		paramWord = "parameters"
	}
	summary := fmt.Sprintf("convert an unlabeled %d-parameter Gom function value to a raw Go func value", n)
	input := fmt.Sprintf("unlabeled Gom function with %d %s in the Gom view", n, paramWord)
	if n == 0 {
		summary = "convert a Gom `Unit -> r` thunk value to a raw Go func value"
		input = "Gom `Unit -> r` thunk in the Gom view"
	}
	rows := []inspectionRow{
		{kind: "adapter", name: name, summary: summary},
		{kind: "property", name: "direction", summary: "gom-to-go"},
		{kind: "property", name: "arity", summary: fmt.Sprintf("%d", n)},
		{kind: "property", name: "input", summary: input},
		{kind: "property", name: "output", summary: fmt.Sprintf("Go.Func%d raw-view value", n)},
		{kind: "property", name: "use", summary: fmt.Sprintf("apply directly as `Go.%s f`; the adapter name is not a first-class function value", name)},
		{kind: "reference", name: "spec", summary: "docs/spec.md section 8.8"},
	}
	return renderGoRows("member", "Go."+name, rows)
}

func renderGoFnAdapterInspection(n int) string {
	name := fmt.Sprintf("fn%d", n)
	rows := []inspectionRow{
		{kind: "adapter", name: name, summary: fmt.Sprintf("convert a Go.Func%d raw func value to a curried Gom function value", n)},
		{kind: "property", name: "direction", summary: "go-to-gom"},
		{kind: "property", name: "arity", summary: fmt.Sprintf("%d", n)},
		{kind: "property", name: "input", summary: fmt.Sprintf("Go.Func%d raw-view value", n)},
		{kind: "property", name: "output", summary: "curried Gom function in the Gom view"},
		{kind: "property", name: "use", summary: fmt.Sprintf("apply directly as `Go.%s f`; the adapter name is not a first-class function value", name)},
		{kind: "reference", name: "spec", summary: "docs/spec.md section 8.8"},
	}
	return renderGoRows("member", "Go."+name, rows)
}

func renderGoRows(kind, module string, rows []inspectionRow) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// synthetic compiler-registered %s inspection for %s.\n", kind, module)
	b.WriteString("// Read-only output, not a valid .gomi seed; do not use it as interface input.\n")
	b.WriteString("// Rows use `row <kind> <name> - <summary>`; they are compiler inventory annotations, not .gomi syntax.\n\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "row %s %s - %s\n", row.kind, row.name, row.summary)
	}
	return b.String()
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

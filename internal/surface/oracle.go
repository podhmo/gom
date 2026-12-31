package surface

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// GeneratedUnit is one freshly generated Go source unit. Name is used
// only for parse error attribution; Source must be the compile's
// in-memory output rather than a possibly stale file read from disk.
type GeneratedUnit struct {
	Name   string
	Source []byte
}

// OracleInfo is the additive `oracle` object emitted when
// `gom surface -check-generated` is requested.
type OracleInfo struct {
	Status     string          `json:"status"`
	Missing    []OracleFinding `json:"missing"`
	Unexpected []OracleFinding `json:"unexpected"`
}

// OracleFinding identifies one physical surface mismatch. Surface is
// the physical kind (`type`, `function`, `variable`, `method`, or
// `field`); Row ties the finding back to the inventory row when one
// exists.
type OracleFinding struct {
	Surface string `json:"surface"`
	Name    string `json:"name"`
	Owner   string `json:"owner,omitempty"`
	Row     string `json:"row,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

type physicalSurface struct {
	types        map[string]*physicalType
	funcs        map[string]bool
	vars         map[string]bool
	methods      []physicalMethod
	packageNames map[string]string
	methodDecls  map[string]bool
	duplicates   []physicalDuplicate
}

type physicalDuplicate struct {
	surface string
	name    string
	owner   string
}

type physicalType struct {
	structType bool
	fields     map[string]bool
}

type physicalMethod struct {
	name     string
	receiver string
	base     string
}

// CheckGenerated reparses freshly generated Go units and checks the
// inventory against that physical surface. It also scans handwritten
// production .go files in handwrittenDir and appends exported additive
// package-level symbols to inv as origin=handwritten rows. The function
// intentionally performs no type-information join.
func CheckGenerated(inv *Inventory, units []GeneratedUnit, handwrittenDir string, generatedFiles map[string]bool) (*OracleInfo, error) {
	if inv == nil {
		return nil, fmt.Errorf("surface oracle: nil inventory")
	}
	phys, err := parsePhysicalSurface(units)
	if err != nil {
		return nil, err
	}

	missing := []OracleFinding{}
	unexpected := []OracleFinding{}
	expectedTypes := map[string]bool{}
	expectedFuncs := map[string]bool{}
	expectedVars := map[string]bool{}
	expectedMethods := map[string]bool{}
	expectedSealingMethods := map[string]bool{}
	expectedFields := map[string]bool{}

	addMissing := func(surface, name, owner string, row Row) {
		missing = append(missing, OracleFinding{
			Surface: surface,
			Name:    name,
			Owner:   owner,
			Row:     rowLabel(row),
			Detail:  "inventory row missing from generated Go",
		})
	}
	expectType := func(name string, row Row) {
		if name == "" {
			return
		}
		expectedTypes[name] = true
		if phys.types[name] == nil {
			addMissing("type", name, "", row)
		}
	}
	expectFunc := func(name string, row Row) {
		if name == "" {
			return
		}
		expectedFuncs[name] = true
		if !phys.funcs[name] {
			addMissing("function", name, "", row)
		}
	}
	expectVar := func(name string, row Row) {
		if name == "" {
			return
		}
		expectedVars[name] = true
		if !phys.vars[name] {
			addMissing("variable", name, "", row)
		}
	}
	expectMethod := func(receiver, name string, row Row) {
		if receiver == "" || name == "" {
			return
		}
		expectedMethods[methodKey(receiver, name)] = true
		if !phys.hasMethod(receiver, name) {
			addMissing("method", name, receiver, row)
		}
	}
	expectField := func(owner, name string, row Row) {
		if owner == "" || name == "" {
			return
		}
		expectedFields[owner+"\x00"+name] = true
		t := phys.types[owner]
		if t == nil || !t.structType || !t.fields[name] {
			addMissing("field", name, owner, row)
		}
	}

	for _, row := range inv.Rows {
		switch row.Kind {
		case "type", "variant":
			expectType(rowGoName(row), row)
		case "record_field":
			if row.Access != "field" {
				continue
			}
			owner := ""
			if row.Owner != nil {
				owner = row.Owner.Go
			}
			expectField(owner, rowGoName(row), row)
		case "variant_payload":
			owner := ""
			if row.Variant != nil {
				owner = row.Variant.Go
			}
			expectField(owner, rowGoName(row), row)
		case "member":
			if row.Origin == "extern-backing" || row.Origin == "handwritten" {
				continue
			}
			switch row.MemberKind {
			case "function":
				expectFunc(rowGoName(row), row)
			case "variable":
				expectVar(rowGoName(row), row)
			}
		case "method_impl":
			if row.Go != nil && row.Go.PackageFunction != nil {
				expectFunc(row.Go.PackageFunction.Name, row)
			}
			if row.Go != nil && row.Go.Method != nil {
				expectMethod(row.Go.Method.Receiver, row.Go.Method.Name, row)
			}
		case "generated_internal":
			if row.Role == "sum-sealing-method" {
				continue
			}
			if row.Role == "top-level-pattern-temporary" {
				expectVar(rowGoName(row), row)
			} else {
				expectFunc(rowGoName(row), row)
			}
		}
	}

	// Sum sealing is a logical inventory role on the owner type, while
	// generated Go repeats the method on every variant struct.
	for _, row := range inv.Rows {
		if row.Kind != "generated_internal" || row.Role != "sum-sealing-method" || row.Owner == nil {
			continue
		}
		methodName := rowGoName(row)
		if methodName == "" {
			continue
		}
		seenVariant := false
		for _, variant := range inv.Rows {
			if variant.Kind != "variant" || variant.Owner == nil || variant.Owner.Gom != row.Owner.Gom {
				continue
			}
			seenVariant = true
			receiver := rowGoName(variant)
			expectedSealingMethods[receiver+"\x00"+methodName] = true
			if !phys.hasMethodOnBase(receiver, methodName) {
				addMissing("method", methodName, receiver, row)
			}
		}
		if !seenVariant {
			missing = append(missing, OracleFinding{
				Surface: "method",
				Name:    methodName,
				Owner:   row.Owner.Go,
				Row:     rowLabel(row),
				Detail:  "sum sealing role has no inventory variants",
			})
		}
	}

	for _, name := range sortedKeysTypes(phys.types) {
		if !expectedTypes[name] {
			unexpected = append(unexpected, OracleFinding{Surface: "type", Name: name, Detail: "generated Go type has no inventory row"})
			continue
		}
		t := phys.types[name]
		if !t.structType {
			continue
		}
		for _, field := range sortedKeysBool(t.fields) {
			if field == "_" || expectedFields[name+"\x00"+field] {
				continue
			}
			unexpected = append(unexpected, OracleFinding{Surface: "field", Name: field, Owner: name, Detail: "generated Go field has no inventory row"})
		}
	}
	for _, name := range sortedKeysBool(phys.funcs) {
		if !expectedFuncs[name] {
			unexpected = append(unexpected, OracleFinding{Surface: "function", Name: name, Detail: "generated Go function has no inventory row"})
		}
	}
	for _, name := range sortedKeysBool(phys.vars) {
		if name != "_" && !expectedVars[name] {
			unexpected = append(unexpected, OracleFinding{Surface: "variable", Name: name, Detail: "generated Go variable has no inventory row"})
		}
	}
	for _, m := range phys.methods {
		if expectedMethods[methodKey(m.receiver, m.name)] || expectedSealingMethods[m.base+"\x00"+m.name] {
			continue
		}
		unexpected = append(unexpected, OracleFinding{Surface: "method", Name: m.name, Owner: m.receiver, Detail: "generated Go method has no inventory row"})
	}
	for _, d := range phys.duplicates {
		unexpected = append(unexpected, OracleFinding{
			Surface: d.surface,
			Name:    d.name,
			Owner:   d.owner,
			Detail:  "generated Go declares this surface more than once",
		})
	}

	sortFindings(missing)
	sortFindings(unexpected)
	status := "match"
	if len(missing) != 0 || len(unexpected) != 0 {
		status = "mismatch"
	}

	if handwrittenDir != "" {
		handwritten, err := scanHandwritten(handwrittenDir, generatedFiles, inv)
		if err != nil {
			return nil, err
		}
		inv.Rows = append(inv.Rows, handwritten...)
		sortRows(inv.Rows)
	}
	return &OracleInfo{Status: status, Missing: missing, Unexpected: unexpected}, nil
}

func parsePhysicalSurface(units []GeneratedUnit) (*physicalSurface, error) {
	out := &physicalSurface{
		types:        map[string]*physicalType{},
		funcs:        map[string]bool{},
		vars:         map[string]bool{},
		packageNames: map[string]string{},
		methodDecls:  map[string]bool{},
	}
	claimPackageName := func(name, surface string) {
		if name == "" || name == "_" {
			return
		}
		if prev, dup := out.packageNames[name]; dup {
			if name != "init" || prev != "function" || surface != "function" {
				out.duplicates = append(out.duplicates, physicalDuplicate{surface: surface, name: name})
			}
			return
		}
		out.packageNames[name] = surface
	}
	for _, unit := range units {
		name := unit.Name
		if name == "" {
			name = "<generated>.go"
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, unit.Source, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("surface oracle: parse generated Go %s: %w", name, err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						claimPackageName(spec.Name.Name, "type")
						pt := &physicalType{fields: map[string]bool{}}
						if st, ok := spec.Type.(*ast.StructType); ok {
							pt.structType = true
							for _, field := range st.Fields.List {
								for _, name := range field.Names {
									if name.Name == "_" {
										continue
									}
									if pt.fields[name.Name] {
										out.duplicates = append(out.duplicates, physicalDuplicate{surface: "field", name: name.Name, owner: spec.Name.Name})
										continue
									}
									pt.fields[name.Name] = true
								}
							}
						}
						out.types[spec.Name.Name] = pt
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							claimPackageName(name.Name, "variable")
							out.vars[name.Name] = true
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil || len(d.Recv.List) == 0 {
					claimPackageName(d.Name.Name, "function")
					out.funcs[d.Name.Name] = true
					continue
				}
				receiver, base := receiverShape(d.Recv.List[0].Type)
				m := physicalMethod{name: d.Name.Name, receiver: receiver, base: base}
				key := base + "\x00" + d.Name.Name
				if out.methodDecls[key] {
					out.duplicates = append(out.duplicates, physicalDuplicate{surface: "method", name: d.Name.Name, owner: receiver})
					continue
				}
				out.methodDecls[key] = true
				out.methods = append(out.methods, m)
			}
		}
	}
	sort.Slice(out.methods, func(i, j int) bool {
		if out.methods[i].receiver != out.methods[j].receiver {
			return out.methods[i].receiver < out.methods[j].receiver
		}
		return out.methods[i].name < out.methods[j].name
	})
	return out, nil
}

func receiverShape(expr ast.Expr) (string, string) {
	switch e := expr.(type) {
	case *ast.StarExpr:
		shape, base := receiverShape(e.X)
		return "*" + shape, base
	case *ast.Ident:
		return e.Name, e.Name
	case *ast.IndexExpr:
		return receiverShape(e.X)
	case *ast.IndexListExpr:
		return receiverShape(e.X)
	case *ast.ParenExpr:
		return receiverShape(e.X)
	default:
		return "", ""
	}
}

func (p *physicalSurface) hasMethod(receiver, name string) bool {
	for _, m := range p.methods {
		if m.receiver == receiver && m.name == name {
			return true
		}
	}
	return false
}

func (p *physicalSurface) hasMethodOnBase(base, name string) bool {
	for _, m := range p.methods {
		if m.base == base && m.name == name {
			return true
		}
	}
	return false
}

func methodKey(receiver, name string) string {
	return receiver + "\x00" + name
}

func rowGoName(row Row) string {
	if row.Go == nil {
		return ""
	}
	return row.Go.Name
}

func rowLabel(row Row) string {
	if row.Gom == "" {
		return row.Kind
	}
	return row.Kind + ":" + row.Gom
}

func scanHandwritten(dir string, generatedFiles map[string]bool, inv *Inventory) ([]Row, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	owned := map[string]bool{}
	for _, row := range inv.Rows {
		if name := rowGoName(row); name != "" {
			owned[name] = true
		}
		if row.Go != nil && row.Go.PackageFunction != nil {
			owned[row.Go.PackageFunction.Name] = true
		}
	}
	var out []Row
	for _, path := range paths {
		base := filepath.Base(path)
		if strings.HasSuffix(base, "_test.go") || generatedFiles[base] {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if generatedByTool(src) {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("surface oracle: parse handwritten Go %s: %w", path, err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || !d.Name.IsExported() || owned[d.Name.Name] {
					continue
				}
				out = append(out, handwrittenRow(base, "function", d.Name.Name))
			case *ast.GenDecl:
				memberKind := ""
				switch d.Tok {
				case token.TYPE:
					memberKind = "type"
				case token.VAR:
					memberKind = "variable"
				case token.CONST:
					memberKind = "constant"
				}
				if memberKind == "" {
					continue
				}
				for _, spec := range d.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						if spec.Name.IsExported() && !owned[spec.Name.Name] {
							out = append(out, handwrittenRow(base, memberKind, spec.Name.Name))
						}
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							if name.IsExported() && !owned[name.Name] {
								out = append(out, handwrittenRow(base, memberKind, name.Name))
							}
						}
					}
				}
			}
		}
	}
	return out, nil
}

func generatedByTool(src []byte) bool {
	head := src
	if len(head) > 2048 {
		head = head[:2048]
	}
	return bytes.Contains(head, []byte("Code generated")) && bytes.Contains(head, []byte("DO NOT EDIT"))
}

func handwrittenRow(file, memberKind, name string) Row {
	return Row{
		Kind:       "member",
		File:       file,
		MemberKind: memberKind,
		Origin:     "handwritten",
		Go:         simpleGo(name),
	}
}

func sortedKeysBool(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysTypes(m map[string]*physicalType) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortFindings(findings []OracleFinding) {
	sort.Slice(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Surface != b.Surface {
			return a.Surface < b.Surface
		}
		if a.Owner != b.Owner {
			return a.Owner < b.Owner
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Row != b.Row {
			return a.Row < b.Row
		}
		return a.Detail < b.Detail
	})
}

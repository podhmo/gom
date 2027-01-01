// Package surface builds the compiler-owned structured inventory of
// the Go surface a Gom package emits. It joins Core declarations,
// codegen's emitted-name ledger, and .gomi visibility facts; generated
// Go reparsing is a separate integration oracle, not the inventory's
// source of truth.
package surface

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/iface"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
)

// SchemaV1 is the initial deterministic JSON inventory schema.
const SchemaV1 = "gom.surface.v1"

// Inventory is the canonical output document of `gom surface`.
type Inventory struct {
	Schema  string      `json:"schema"`
	Package PackageInfo `json:"package"`
	Rows    []Row       `json:"rows"`
	Oracle  *OracleInfo `json:"oracle,omitempty"`
}

// PackageInfo identifies the package unit the inventory describes.
type PackageInfo struct {
	Name  string   `json:"name"`
	Files []string `json:"files"`
}

// Row is one inventory row. The row shape is deliberately flat for
// reviewable diffs; kind determines which optional fields are present.
type Row struct {
	Kind           string          `json:"kind"`
	Gom            string          `json:"gom,omitempty"`
	File           string          `json:"file,omitempty"`
	Visibility     string          `json:"visibility,omitempty"`
	Representation string          `json:"representation,omitempty"`
	Access         string          `json:"access,omitempty"`
	MemberKind     string          `json:"member_kind,omitempty"`
	Origin         string          `json:"origin,omitempty"`
	Role           string          `json:"role,omitempty"`
	Owner          *TypeRef        `json:"owner,omitempty"`
	Variant        *VariantRef     `json:"variant,omitempty"`
	Receiver       *TypeRef        `json:"receiver,omitempty"`
	Gomi           *MethodGomi     `json:"gomi,omitempty"`
	Go             *GoFacets       `json:"go,omitempty"`
	Logical        *LogicalSurface `json:"logical,omitempty"`
}

// LogicalSurface is the minimal Gom-level contract carried next to the
// physical Go facets. Type is rendered in Gom surface syntax and keeps
// function parameter labels; TypeParams records a declared type's
// parameters in source order. The representation is additive within
// gom.surface.v1 and intentionally does not try to prove semantic
// compatibility.
type LogicalSurface struct {
	Type       string   `json:"type,omitempty"`
	TypeParams []string `json:"type_params,omitempty"`
}

// TypeRef names a Gom type and its generated Go spelling.
type TypeRef struct {
	Gom        string `json:"gom"`
	Go         string `json:"go,omitempty"`
	Exported   bool   `json:"exported"`
	Visibility string `json:"visibility,omitempty"`
}

// VariantRef names a sum variant and its generated Go struct.
type VariantRef struct {
	Gom      string `json:"gom"`
	Go       string `json:"go,omitempty"`
	Exported bool   `json:"exported"`
}

// MethodGomi is the two-part .gomi visibility of an @method
// implementation: package-level function visibility and receiver-method
// contract visibility are related but intentionally separate.
type MethodGomi struct {
	Function       string `json:"function"`
	MethodContract string `json:"method_contract"`
}

// GoFacets is the generated-Go side of a row. Ordinary rows use
// Name/Exported; method rows use PackageFunction and Method.
type GoFacets struct {
	Name            string    `json:"name,omitempty"`
	Exported        *bool     `json:"exported,omitempty"`
	PackageFunction *GoName   `json:"package_function,omitempty"`
	Method          *GoMethod `json:"method,omitempty"`
}

// GoName is one generated Go identifier and its exportedness.
type GoName struct {
	Name     string `json:"name"`
	Exported bool   `json:"exported"`
}

// GoMethod is the receiver-method facet of an @method implementation.
type GoMethod struct {
	Name     string `json:"name"`
	Exported bool   `json:"exported"`
	Receiver string `json:"receiver"`
}

// Facts carries the .gomi visibility oracle of the inventory's own
// package. A zero Facts means no interface was observed, so every
// member is hidden.
type Facts struct {
	Present     bool
	Public      map[string]bool
	Abstract    map[string]bool
	RoleMethods map[string]bool
}

// FactsFromGOMI extracts the visibility facts inventory needs from a
// .gomi source. Parse diagnostics belong to the compile/check pipeline;
// a partial or invalid parse simply yields no public names here.
func FactsFromGOMI(src []byte) Facts {
	f, _ := syntax.ParseInterface(src, "<surface-facts>.gomi")
	out := Facts{
		Present:     true,
		Public:      iface.PublicNames(f),
		Abstract:    iface.AbstractTypeNames(f),
		RoleMethods: map[string]bool{},
	}
	for name := range iface.ScanRoleMethod(src) {
		out.RoleMethods[name] = true
	}
	return out
}

type emitKey struct {
	kind string
	gom  string
}

type typeInfo struct {
	decl           *core.TypeDecl
	goName         string
	visibility     string
	representation string
	file           string
	ref            TypeRef
}

// Build constructs the deterministic inventory of one package unit.
// Results must be the production implementation results of that unit;
// test-only members and nil phase artifacts are ignored. The function
// does not diagnose compile failure — the CLI emits diagnostics first
// and only calls Build for a successful package.
func Build(results []*build.Result, facts Facts) (*Inventory, error) {
	if facts.Public == nil {
		facts.Public = map[string]bool{}
	}
	if facts.Abstract == nil {
		facts.Abstract = map[string]bool{}
	}
	if facts.RoleMethods == nil {
		facts.RoleMethods = map[string]bool{}
	}

	pkg := ""
	fileSet := map[string]bool{}
	emit := map[emitKey]coreEmit{}
	var emitList []coreEmit
	seenEmit := map[emitKey]bool{}
	for _, r := range results {
		if r == nil {
			continue
		}
		if r.Typed != nil && pkg == "" {
			pkg = r.Typed.Package
		}
		if r.File != nil && r.File.Sp.File != "" {
			fileSet[inventoryFile(r.File.Sp.File)] = true
		}
		names := r.EmitNames
		if names == nil && r.Output != nil {
			names = r.Output.EmitNames
		}
		for _, n := range names {
			e := coreEmit{kind: n.Kind, gom: n.GomName, name: n.Name}
			k := emitKey{kind: e.kind, gom: e.gom}
			if _, ok := emit[k]; !ok {
				emit[k] = e
			}
			if !seenEmit[k] {
				seenEmit[k] = true
				emitList = append(emitList, e)
			}
		}
	}
	if pkg == "" {
		return nil, fmt.Errorf("surface: no typed package unit")
	}

	typeByGom := map[string]typeInfo{}
	var rows []Row

	addRow := func(row Row) {
		rows = append(rows, row)
	}

	// First pass: type rows and their lookup table. Methods need the
	// receiver type's generated spelling even when the method declaration
	// appears before the type declaration in a file.
	for _, r := range results {
		if r == nil || r.Core == nil || r.Core.TestOnlyFile {
			continue
		}
		for _, d := range r.Core.Decls {
			td, ok := d.(*core.TypeDecl)
			if !ok || td.Sym == nil {
				continue
			}
			name := td.Sym.Name
			visibility := typeVisibility(name, td, facts)
			representation := representationOf(td)
			goName := emitName(emit, "type", name)
			ref := TypeRef{Gom: name, Go: goName, Exported: exportedName(goName), Visibility: visibility}
			typeByGom[name] = typeInfo{decl: td, goName: goName, visibility: visibility, representation: representation, file: td.Sp.File, ref: ref}
			addRow(Row{
				Kind:           "type",
				Gom:            name,
				File:           td.Sp.File,
				Visibility:     visibility,
				Representation: representation,
				Go:             simpleGo(goName),
				Logical:        typeLogical(td),
			})
		}
	}

	// Second pass: representation detail rows and user/member rows.
	for _, r := range results {
		if r == nil || r.Core == nil || r.Core.TestOnlyFile {
			continue
		}
		for _, d := range r.Core.Decls {
			switch d := d.(type) {
			case *core.TypeDecl:
				addTypeDetailRows(&rows, d, typeByGom, emit)
			case *core.FuncDecl:
				if d.Method {
					addRow(methodRow(d, typeByGom, emit, facts))
					continue
				}
				addRow(memberRow(d.Sym, d.Sp.File, "function", d.Extern, d.Exported, emit, facts, functionLogical(d)))
			case *core.VarDecl:
				if d.DiagName != "" {
					addRow(internalRow("top-level-pattern-temporary", d.Sym.Name, d.Sp.File, emitName(emit, "var", d.Sym.Name), nil))
					continue
				}
				addRow(memberRow(d.Sym, d.Sp.File, "variable", d.Extern, d.Exported, emit, facts, variableLogical(d)))
			case *core.TestDecl:
				// Tests are not production package surface.
			default:
				panic("unreachable")
			}
		}
	}

	// Generated-internal rows come from codegen's ledger, plus the
	// registration helpers whose names are derived from the emitted type
	// names rather than recorded in the collision ledger.
	seenInternal := map[string]bool{}
	addInternal := func(row Row) {
		key := row.Role + "\x00" + row.Gom + "\x00" + row.File + "\x00" + goSortKey(row.Go)
		if seenInternal[key] {
			return
		}
		seenInternal[key] = true
		addRow(row)
	}
	for _, e := range emitList {
		if e.kind != "marker" && e.kind != "internal" {
			continue
		}
		role := internalRole(e)
		var owner *TypeRef
		if e.kind == "marker" {
			if info, ok := typeByGom[e.gom]; ok {
				ref := info.ref
				owner = &ref
			}
		}
		addInternal(internalRow(role, e.gom, "", e.name, owner))
	}
	for _, info := range typeByGom {
		if info.representation != "record" && info.representation != "one-field-defined-type" && info.representation != "sum" {
			continue
		}
		owner := info.ref
		addInternal(internalRow("show-registration-helper", info.decl.Sym.Name, info.file, "gomShowInit_"+info.goName, &owner))
	}

	for i := range rows {
		rows[i].File = inventoryFile(rows[i].File)
	}
	files := make([]string, 0, len(fileSet))
	for f := range fileSet {
		files = append(files, f)
	}
	sort.Strings(files)
	sortRows(rows)
	return &Inventory{Schema: SchemaV1, Package: PackageInfo{Name: pkg, Files: files}, Rows: rows}, nil
}

type coreEmit struct {
	kind string
	gom  string
	name string
}

func emitName(emit map[emitKey]coreEmit, kind, gom string) string {
	return emit[emitKey{kind: kind, gom: gom}].name
}

func typeVisibility(name string, td *core.TypeDecl, facts Facts) string {
	if !facts.Public[name] {
		return "hidden"
	}
	if facts.Abstract[name] {
		return "public-abstract"
	}
	if _, ok := td.Body.(*core.TAlias); ok {
		return "public-alias"
	}
	return "public-transparent"
}

func representationOf(td *core.TypeDecl) string {
	switch b := td.Body.(type) {
	case *core.TSum:
		return "sum"
	case *core.TRecord:
		if b.Defined {
			return "one-field-defined-type"
		}
		return "record"
	case *core.TAlias:
		return "alias"
	case *core.TAbstract:
		return "abstract"
	default:
		panic("unreachable")
	}
}

func addTypeDetailRows(rows *[]Row, td *core.TypeDecl, typeByGom map[string]typeInfo, emit map[emitKey]coreEmit) {
	info := typeByGom[td.Sym.Name]
	owner := info.ref
	switch b := td.Body.(type) {
	case *core.TRecord:
		for i := range b.Fields {
			f := &b.Fields[i]
			access := "field"
			if b.Defined {
				access = "defined-type-conversion"
			}
			*rows = append(*rows, Row{
				Kind:    "record_field",
				Gom:     f.Name,
				File:    f.Sp.File,
				Access:  access,
				Owner:   &owner,
				Go:      simpleGo(core.ExportName(f.Name)),
				Logical: logicalType(f.Type),
			})
		}
	case *core.TSum:
		for i := range b.Variants {
			v := &b.Variants[i]
			if v.Sym == nil {
				continue
			}
			variantGom := td.Sym.Name + "." + v.Sym.Name
			variantGo := emitName(emit, "variant", variantGom)
			vref := &VariantRef{Gom: v.Sym.Name, Go: variantGo, Exported: exportedName(variantGo)}
			*rows = append(*rows, Row{
				Kind:  "variant",
				Gom:   variantGom,
				File:  v.Sp.File,
				Owner: &owner,
				Go:    simpleGo(variantGo),
			})
			for j := range v.Fields {
				f := &v.Fields[j]
				gomName := f.Name
				if gomName == "" {
					if f.Label != "" {
						gomName = "~" + f.Label
					} else {
						gomName = fmt.Sprintf("%d", f.Index)
					}
				}
				*rows = append(*rows, Row{
					Kind:    "variant_payload",
					Gom:     gomName,
					File:    f.Sp.File,
					Access:  "field",
					Owner:   &owner,
					Variant: vref,
					Go:      simpleGo(payloadGoName(f)),
					Logical: logicalType(f.Type),
				})
			}
		}
	case *core.TAlias, *core.TAbstract:
		// No field or payload rows.
	default:
		panic("unreachable")
	}
}

func payloadGoName(f *core.TField) string {
	if f.Name != "" {
		return core.ExportName(f.Name)
	}
	if f.Label != "" {
		return core.ExportName(f.Label)
	}
	return fmt.Sprintf("V%d", f.Index)
}

func memberRow(sym *resolve.Symbol, file, kind string, extern, exported bool, emit map[emitKey]coreEmit, facts Facts, logical *LogicalSurface) Row {
	name := ""
	if sym != nil {
		name = sym.Name
	}
	ledgerKind := "var"
	if kind == "function" {
		ledgerKind = "func"
	}
	goName := emitName(emit, ledgerKind, name)
	visibility := "hidden"
	if exported || facts.Public[name] {
		visibility = "positive"
	}
	origin := "compiler-generated"
	if extern {
		origin = "extern-backing"
	}
	return Row{
		Kind:       "member",
		Gom:        name,
		File:       file,
		MemberKind: kind,
		Origin:     origin,
		Visibility: visibility,
		Go:         simpleGo(goName),
		Logical:    logical,
	}
}

func methodRow(d *core.FuncDecl, typeByGom map[string]typeInfo, emit map[emitKey]coreEmit, facts Facts) Row {
	name := ""
	if d.Sym != nil {
		name = d.Sym.Name
	}
	pkgName := emitName(emit, "func", name)
	methodName := d.MethodName
	if methodName == "" {
		methodName = core.ExportName(name)
	}
	functionVisibility := "hidden"
	contract := "absent"
	if facts.Public[name] {
		if facts.RoleMethods[name] {
			contract = "role-method"
		} else {
			functionVisibility = "positive"
			contract = "positive"
		}
	}
	receiver := TypeRef{}
	receiverSpelling := ""
	if len(d.Fn.Params) > 0 {
		receiver, receiverSpelling = receiverInfo(d.Fn.Params[0].Typ, typeByGom)
	}
	return Row{
		Kind:     "method_impl",
		Gom:      name,
		File:     d.Sp.File,
		Origin:   "compiler-generated",
		Receiver: &receiver,
		Gomi:     &MethodGomi{Function: functionVisibility, MethodContract: contract},
		Go: &GoFacets{
			PackageFunction: &GoName{Name: pkgName, Exported: exportedName(pkgName)},
			Method:          &GoMethod{Name: methodName, Exported: exportedName(methodName), Receiver: receiverSpelling},
		},
		Logical: functionLogical(d),
	}
}

func logicalType(t types.Type) *LogicalSurface {
	if t == nil {
		return nil
	}
	return &LogicalSurface{Type: t.String()}
}

func functionLogical(d *core.FuncDecl) *LogicalSurface {
	if d == nil || d.Fn == nil || d.Fn.Sig == nil {
		return nil
	}
	return &LogicalSurface{Type: d.Fn.Sig.String()}
}

func variableLogical(d *core.VarDecl) *LogicalSurface {
	if d == nil {
		return nil
	}
	if d.Typ != nil {
		return logicalType(d.Typ)
	}
	if d.Body != nil && d.Body.Tail != nil {
		return logicalType(d.Body.Tail.Type())
	}
	return nil
}

func typeLogical(td *core.TypeDecl) *LogicalSurface {
	if td == nil {
		return nil
	}
	out := &LogicalSurface{}
	for _, v := range td.TypeParams {
		out.TypeParams = append(out.TypeParams, v.String())
	}
	if alias, ok := td.Body.(*core.TAlias); ok {
		out.Type = alias.Type.String()
	}
	if out.Type == "" && len(out.TypeParams) == 0 {
		return nil
	}
	return out
}

func receiverInfo(t types.Type, typeByGom map[string]typeInfo) (TypeRef, string) {
	t = types.Chase(t)
	pointer := false
	if con, ok := t.(*types.Con); ok && con.Qual == "" && con.Name == "Ptr" && len(con.Args) == 1 {
		pointer = true
		t = types.Chase(con.Args[0])
	}
	ref := TypeRef{}
	if con, ok := t.(*types.Con); ok && con.Qual == "" {
		if info, ok := typeByGom[con.Name]; ok {
			ref = info.ref
		} else {
			ref = TypeRef{Gom: con.Name}
		}
	}
	spelling := ref.Go
	if pointer && spelling != "" {
		spelling = "*" + spelling
	}
	return ref, spelling
}

func internalRow(role, gom, file, goName string, owner *TypeRef) Row {
	return Row{
		Kind:   "generated_internal",
		Gom:    gom,
		File:   file,
		Role:   role,
		Origin: "compiler-generated",
		Owner:  owner,
		Go:     simpleGo(goName),
	}
}

func internalRole(e coreEmit) string {
	if e.kind == "marker" {
		return "sum-sealing-method"
	}
	name := e.name
	switch {
	case strings.HasPrefix(name, "gomShowInit_"):
		return "show-registration-helper"
	case strings.HasPrefix(name, "gomEq"):
		return "equality-helper"
	case strings.HasPrefix(name, "gomShow"):
		return "display-helper"
	case strings.HasPrefix(name, "gomExternWitness"):
		return "extern-witness-helper"
	default:
		return "generated-helper"
	}
}

func simpleGo(name string) *GoFacets {
	if name == "" {
		return &GoFacets{}
	}
	exported := exportedName(name)
	return &GoFacets{Name: name, Exported: &exported}
}

func inventoryFile(path string) string {
	if path == "" {
		return ""
	}
	return filepath.Base(path)
}

func exportedName(name string) bool {
	if name == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(r)
}

func sortRows(rows []Row) {
	rank := map[string]int{
		"type":               0,
		"variant":            1,
		"record_field":       2,
		"variant_payload":    3,
		"member":             4,
		"method_impl":        5,
		"generated_internal": 6,
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if rank[a.Kind] != rank[b.Kind] {
			return rank[a.Kind] < rank[b.Kind]
		}
		if a.Gom != b.Gom {
			return a.Gom < b.Gom
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return goSortKey(a.Go) < goSortKey(b.Go)
	})
}

func goSortKey(goFacets *GoFacets) string {
	if goFacets == nil {
		return ""
	}
	if goFacets.Name != "" {
		return goFacets.Name
	}
	if goFacets.PackageFunction != nil {
		return goFacets.PackageFunction.Name
	}
	if goFacets.Method != nil {
		return goFacets.Method.Name
	}
	return ""
}

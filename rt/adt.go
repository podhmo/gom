package rt

import (
	"reflect"
	"sort"
	"strings"
	"sync"
)

// ADTConstructorFunc constructs one variant value from positional
// payload arguments. Generated code registers these closures only for
// instantiations whose type arguments are known at compile time.
type ADTConstructorFunc func(args ...any) any

// ADTFieldSchema is the compiler-facing shape of one variant payload
// slot. Name is the Gom field name for named payload, Label is the
// labeled-argument spelling without `~`, and both empty means a
// positional slot.
type ADTFieldSchema struct {
	Name  string
	Label string
}

// ADTVariantSchema is the compiler-facing registration shape of one
// variant. Type is the variant representation type. Construct is nil
// in schema-only registrations (notably generic ADTs); concrete
// instantiation support is added with RegisterADTConstructors.
type ADTVariantSchema struct {
	Name      string
	Type      reflect.Type
	Fields    []ADTFieldSchema
	Construct ADTConstructorFunc
}

// ADTConstructor is the compiler-facing registration shape of a
// constructor for one concrete instantiation of a possibly generic
// ADT.
type ADTConstructor struct {
	Name      string
	Type      reflect.Type
	Fields    []ADTFieldSchema
	Construct ADTConstructorFunc
}

// ADTField is one normalized payload slot. Type is the reflected field
// type of the variant representation carried by the surrounding
// ADTVariant. Positional is true when neither Name nor Label is set.
type ADTField struct {
	Name       string
	Label      string
	Index      int
	Type       reflect.Type
	Positional bool
}

// ADTVariant is one normalized variant. Type is the schema variant
// representation unless a concrete constructor registration supplied
// a more exact representation for the queried instantiation. A nil
// Construct means this instantiation is schema-only: its shape is
// known, but the compiler emitted no constructor closure for it.
type ADTVariant struct {
	Name      string
	Type      reflect.Type
	Fields    []ADTField
	Construct ADTConstructorFunc
}

// ADT is the normalized metadata for one sum type. Owner is the type
// passed to LookupADT. SchemaOwner is the owner registration that
// supplied the shape; for a generic ADT it is the `[any]` schema
// instantiation, so Owner and SchemaOwner differ for concrete lookups.
type ADT struct {
	Owner       reflect.Type
	SchemaOwner reflect.Type
	Name        string
	PackagePath string
	TypeParams  int
	Variants    []ADTVariant
}

type adtSchema struct {
	owner       reflect.Type
	name        string
	packagePath string
	typeParams  int
	key         string
	variants    []ADTVariant
}

var adtMu sync.RWMutex
var adtSchemas = map[reflect.Type]*adtSchema{}
var adtSchemaKeys = map[string]reflect.Type{}
var adtConstructors = map[reflect.Type]map[string]ADTVariant{}

// RegisterADT records the schema of one sum type. Registration is
// idempotent; the first registration wins. It returns false for
// malformed metadata and true otherwise, matching the generated-code
// registration helpers.
func RegisterADT(owner reflect.Type, typeParams int, variants ...ADTVariantSchema) bool {
	if owner == nil || typeParams < 0 || adtBaseName(owner.Name()) == "" {
		return false
	}
	key := adtTypeKey(owner)
	if key == "" {
		return false
	}
	norm := make([]ADTVariant, len(variants))
	for i, v := range variants {
		fields, ok := normalizeADTFields(v.Type, v.Fields)
		if v.Name == "" || !ok {
			return false
		}
		norm[i] = ADTVariant{Name: v.Name, Type: v.Type, Fields: fields, Construct: v.Construct}
	}

	adtMu.Lock()
	defer adtMu.Unlock()
	if _, exists := adtSchemas[owner]; exists {
		return true
	}
	adtSchemas[owner] = &adtSchema{
		owner:       owner,
		name:        adtBaseName(owner.Name()),
		packagePath: owner.PkgPath(),
		typeParams:  typeParams,
		key:         key,
		variants:    norm,
	}
	if _, exists := adtSchemaKeys[key]; !exists {
		adtSchemaKeys[key] = owner
	}
	return true
}

// RegisterADTConstructors adds constructor closures for one concrete
// owner instantiation. Schema metadata may arrive from the defining
// package before or after this registration; LookupADT merges both.
func RegisterADTConstructors(owner reflect.Type, ctors ...ADTConstructor) bool {
	if owner == nil || adtBaseName(owner.Name()) == "" {
		return false
	}
	norm := make([]ADTVariant, len(ctors))
	for i, c := range ctors {
		fields, ok := normalizeADTFields(c.Type, c.Fields)
		if c.Name == "" || c.Construct == nil || !ok {
			return false
		}
		norm[i] = ADTVariant{Name: c.Name, Type: c.Type, Fields: fields, Construct: c.Construct}
	}

	adtMu.Lock()
	defer adtMu.Unlock()
	m := adtConstructors[owner]
	if m == nil {
		m = map[string]ADTVariant{}
		adtConstructors[owner] = m
	}
	for _, c := range norm {
		if _, exists := m[c.Name]; !exists {
			m[c.Name] = c
		}
	}
	return true
}

// LookupADT returns the metadata registered for owner. A lookup of a
// concrete generic instantiation first merges constructors registered
// for that exact instantiation over the generic schema registered by
// the defining package.
func LookupADT(owner reflect.Type) (ADT, bool) {
	if owner == nil {
		return ADT{}, false
	}
	adtMu.RLock()
	defer adtMu.RUnlock()

	schema := adtSchemas[owner]
	if schema == nil {
		if schemaOwner, ok := adtSchemaKeys[adtTypeKey(owner)]; ok {
			schema = adtSchemas[schemaOwner]
		}
	}
	if schema == nil {
		return ADT{}, false
	}
	out := ADT{
		Owner:       owner,
		SchemaOwner: schema.owner,
		Name:        schema.name,
		PackagePath: schema.packagePath,
		TypeParams:  schema.typeParams,
		Variants:    cloneADTVariants(schema.variants),
	}
	if exact := adtConstructors[owner]; len(exact) > 0 {
		for i := range out.Variants {
			if c, ok := exact[out.Variants[i].Name]; ok {
				out.Variants[i] = cloneADTVariant(c)
			}
		}
	}
	return out, true
}

// ADTs returns every registered owner schema, plus constructor-only
// owners whose schema is available through their generic base. The
// result is sorted for deterministic tooling output.
func ADTs() []ADT {
	adtMu.RLock()
	defer adtMu.RUnlock()
	owners := map[reflect.Type]bool{}
	for owner := range adtSchemas {
		owners[owner] = true
	}
	for owner := range adtConstructors {
		owners[owner] = true
	}
	out := make([]ADT, 0, len(owners))
	for owner := range owners {
		if meta, ok := lookupADTLocked(owner); ok {
			out = append(out, meta)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].PackagePath != out[j].PackagePath {
			return out[i].PackagePath < out[j].PackagePath
		}
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Owner.String() < out[j].Owner.String()
	})
	return out
}

func lookupADTLocked(owner reflect.Type) (ADT, bool) {
	schema := adtSchemas[owner]
	if schema == nil {
		if schemaOwner, ok := adtSchemaKeys[adtTypeKey(owner)]; ok {
			schema = adtSchemas[schemaOwner]
		}
	}
	if schema == nil {
		return ADT{}, false
	}
	out := ADT{
		Owner:       owner,
		SchemaOwner: schema.owner,
		Name:        schema.name,
		PackagePath: schema.packagePath,
		TypeParams:  schema.typeParams,
		Variants:    cloneADTVariants(schema.variants),
	}
	if exact := adtConstructors[owner]; len(exact) > 0 {
		for i := range out.Variants {
			if c, ok := exact[out.Variants[i].Name]; ok {
				out.Variants[i] = cloneADTVariant(c)
			}
		}
	}
	return out, true
}

func normalizeADTFields(t reflect.Type, schema []ADTFieldSchema) ([]ADTField, bool) {
	if t == nil || t.Kind() != reflect.Struct {
		return nil, false
	}
	n := t.NumField()
	if len(schema) == 0 && n > 0 {
		schema = make([]ADTFieldSchema, n)
	}
	if len(schema) != n {
		return nil, false
	}
	out := make([]ADTField, n)
	for i := 0; i < n; i++ {
		out[i] = ADTField{
			Name:       schema[i].Name,
			Label:      schema[i].Label,
			Index:      i,
			Type:       t.Field(i).Type,
			Positional: schema[i].Name == "" && schema[i].Label == "",
		}
	}
	return out, true
}

func cloneADTVariants(in []ADTVariant) []ADTVariant {
	out := make([]ADTVariant, len(in))
	for i, v := range in {
		out[i] = cloneADTVariant(v)
	}
	return out
}

func cloneADTVariant(v ADTVariant) ADTVariant {
	v.Fields = append([]ADTField(nil), v.Fields...)
	return v
}

func adtTypeKey(t reflect.Type) string {
	base := adtBaseName(t.Name())
	if base == "" {
		return ""
	}
	return t.PkgPath() + "\x00" + base
}

func adtBaseName(name string) string {
	if i := strings.IndexByte(name, '['); i >= 0 {
		return name[:i]
	}
	return name
}

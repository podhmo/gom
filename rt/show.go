package rt

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

// TypeOf returns the reflect type of T without depending on a
// representable zero literal. Generated show metadata registrations
// use it for both struct and defined-type representations.
func TypeOf[T any]() reflect.Type { return reflect.TypeOf((*T)(nil)).Elem() }

type showMeta struct {
	variant bool
	ctor    string
	defined bool
	fields  []string // "" is a positional variant payload slot
}

var showTypes sync.Map    // type-show key -> showMeta
var showUnwraps sync.Map  // type-show key -> field representation type
var showTypeKeys sync.Map // reflect.Type -> type-show key

func showTypeKey(t reflect.Type) string {
	if key, ok := showTypeKeys.Load(t); ok {
		return key.(string)
	}
	name := t.Name()
	if i := strings.IndexByte(name, '['); i >= 0 {
		name = name[:i]
	}
	key := t.PkgPath() + "\x00" + name
	showTypeKeys.Store(t, key)
	return key
}

// RegisterShowRecord records the Gom field spellings of a record
// representation. Defined is true for the one-field newtype form
// (`type X F`), whose runtime value is the field value itself.
func RegisterShowRecord(t reflect.Type, defined bool, fields ...string) bool {
	key := showTypeKey(t)
	if _, ok := showTypes.Load(key); ok {
		return true
	}
	showTypes.LoadOrStore(key, showMeta{defined: defined, fields: append([]string(nil), fields...)})
	return true
}

// RegisterShowUnwrap records the underlying field representation of a
// one-field record. Runtime reflection can then convert the defined
// value back to that representation and recurse into composite fields
// instead of treating the whole value as opaque.
func RegisterShowUnwrap(t reflect.Type, unwrap reflect.Type) bool {
	key := showTypeKey(t)
	if _, ok := showUnwraps.Load(key); ok {
		return true
	}
	showUnwraps.LoadOrStore(key, unwrap)
	return true
}

// RegisterShowVariant records the constructor and payload spellings
// of one variant representation.
func RegisterShowVariant(t reflect.Type, ctor string, fields ...string) bool {
	key := showTypeKey(t)
	if _, ok := showTypes.Load(key); ok {
		return true
	}
	showTypes.LoadOrStore(key, showMeta{variant: true, ctor: ctor, fields: append([]string(nil), fields...)})
	return true
}

// ShowRuntime renders a type-erased value in the comparison display
// generated gomShow functions use. Unlike fmt's %v it follows the
// runtime representation of Gom composites — comma-separated slices,
// rt tuples, registered records and variants — while unregistered Go
// values keep fmt's opaque rendering.
func ShowRuntime(v any) string {
	return ShowShape(runtimeShape(reflect.ValueOf(v), 0))
}

// ShowUnit renders Unit while keeping the generated operand
// referenced: interpolation and comparison display know the result
// statically, but the value may be a pattern binding Go still
// requires to be used.
func ShowUnit(struct{}) string { return "()" }

// ShowDisplay renders a top-level runtime-fallback splice. It shares
// ShowRuntime's composite canonicalization, but a root string keeps
// interpolation's unquoted scalar form.
func ShowDisplay(v any) string {
	rv := reflect.ValueOf(v)
	if rv.IsValid() && rv.Kind() == reflect.String {
		if _, ok := lookupShowMeta(rv.Type()); !ok {
			return rv.String()
		}
	}
	return ShowRuntime(v)
}

// runtimeShape converts a reflected compiled-runtime representation into
// the same structural view the evaluator oracle uses. The reflection
// side only discovers representation shape; all rendering and operand
// parenthesis rules live in shape.go.
func runtimeShape(v reflect.Value, depth int) *Shape {
	if depth > 64 {
		return &Shape{Kind: ShapeInvalid, InvalidText: "<cycle>"}
	}
	if !v.IsValid() {
		return &Shape{Kind: ShapeInvalid, InvalidText: fmt.Sprint(nil)}
	}
	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			return &Shape{Kind: ShapeInvalid, InvalidText: "nil"}
		}
		return runtimeShape(v.Elem(), depth)
	}
	t := v.Type()
	if meta, ok := lookupShowMeta(t); ok {
		if meta.variant {
			return runtimeVariantShape(v, meta, depth)
		}
		return runtimeRecordShape(v, meta, depth)
	}
	if v.CanInterface() && v.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
		if err, ok := v.Interface().(error); ok {
			return &Shape{Kind: ShapeOpaque, Opaque: v.Interface(), OpaqueText: ShowError(err)}
		}
	}
	if isTupleType(t) {
		out := &Shape{Kind: ShapeTuple, Elems: make([]*Shape, v.NumField())}
		for i := 0; i < v.NumField(); i++ {
			out.Elems[i] = runtimeShape(v.Field(i), depth+1)
		}
		return out
	}
	if isOptionVariantType(t) {
		if strings.HasSuffix(showTypeKey(t), "Option_None") {
			return &Shape{Kind: ShapeVariant, Name: "None"}
		}
		return &Shape{Kind: ShapeVariant, Name: "Some", Fields: []ShapeField{{Value: runtimeShape(v.Field(0), depth+1)}}}
	}
	if isResultType(t) {
		tag := v.MethodByName("Tag")
		if tag.IsValid() && tag.Type().NumIn() == 0 && tag.Type().NumOut() == 1 {
			out := tag.Call(nil)[0].Uint()
			switch out {
			case 1:
				return &Shape{Kind: ShapeVariant, Name: "Ok", Fields: []ShapeField{{Value: runtimeShape(v.FieldByName("Value"), depth+1)}}}
			case 2:
				return &Shape{Kind: ShapeVariant, Name: "Err", Fields: []ShapeField{{Value: runtimeErrorOperandShape(v.FieldByName("Error"), depth+1)}}}
			}
		}
		return &Shape{Kind: ShapeOpaque, Opaque: v.Interface(), OpaqueText: fmt.Sprintf("%v", v.Interface())}
	}

	switch v.Kind() {
	case reflect.Bool:
		return &Shape{Kind: ShapeBool, Bool: v.Bool()}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return &Shape{Kind: ShapeInt, Int: v.Int()}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return &Shape{Kind: ShapeInt, Int: int64(v.Uint()), Unsigned: true}
	case reflect.Float32:
		return &Shape{Kind: ShapeFloat, Float: v.Float(), FloatWidth: 32}
	case reflect.Float64:
		return &Shape{Kind: ShapeFloat, Float: v.Float(), FloatWidth: 64}
	case reflect.String:
		return &Shape{Kind: ShapeString, String: v.String()}
	case reflect.Slice, reflect.Array:
		if opaqueNamedSliceType(t) {
			return &Shape{Kind: ShapeOpaque, Opaque: v.Interface(), OpaqueText: fmt.Sprintf("%v", v.Interface())}
		}
		return runtimeSliceShape(v, depth+1)
	case reflect.Struct:
		if t.Name() == "" && t.NumField() == 0 {
			return &Shape{Kind: ShapeUnit}
		}
	}
	return &Shape{Kind: ShapeOpaque, Opaque: v.Interface(), OpaqueText: fmt.Sprintf("%v", v.Interface())}
}

func runtimeRecordShape(v reflect.Value, meta showMeta, depth int) *Shape {
	if meta.defined {
		if len(meta.fields) != 1 {
			return &Shape{Kind: ShapeOpaque, Opaque: v.Interface(), OpaqueText: fmt.Sprintf("%v", v.Interface())}
		}
		var field *Shape
		if m, ok := showUnwraps.Load(showTypeKey(v.Type())); ok {
			if uv, ok := convertRuntimeValue(v, m.(reflect.Type)); ok {
				field = runtimeShape(uv, depth+1)
			}
		}
		if field == nil {
			if scalar, ok := runtimeScalarShape(v); ok {
				field = scalar
			} else if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
				field = runtimeSliceShape(v, depth+1)
			} else {
				field = &Shape{Kind: ShapeInvalid, InvalidText: fmt.Sprintf("%v", v.Interface())}
			}
		}
		return &Shape{Kind: ShapeRecord, Fields: []ShapeField{{Name: meta.fields[0], Value: field}}}
	}
	out := &Shape{Kind: ShapeRecord, Fields: make([]ShapeField, len(meta.fields))}
	for i, name := range meta.fields {
		field := &Shape{Kind: ShapeInvalid, InvalidText: "<missing>"}
		if i < v.NumField() {
			field = runtimeShape(v.Field(i), depth+1)
		}
		out.Fields[i] = ShapeField{Name: name, Value: field}
	}
	return out
}

func runtimeVariantShape(v reflect.Value, meta showMeta, depth int) *Shape {
	out := &Shape{Kind: ShapeVariant, Name: meta.ctor, Fields: make([]ShapeField, len(meta.fields))}
	for i, name := range meta.fields {
		field := &Shape{Kind: ShapeInvalid, InvalidText: "<missing>"}
		if i < v.NumField() {
			field = runtimeShape(v.Field(i), depth+1)
		}
		out.Fields[i] = ShapeField{Name: name, Value: field}
	}
	return out
}

// runtimeErrorOperandShape renders the statically error-typed payload of
// the builtin Result representation. A record may implement error while
// also carrying show metadata; inside Result's Error slot the interface
// contract is the observable representation, so the Error() text wins.
func runtimeErrorOperandShape(v reflect.Value, depth int) *Shape {
	staticallyError := v.IsValid() && v.Kind() == reflect.Interface && v.Type().Implements(reflect.TypeOf((*error)(nil)).Elem())
	for v.IsValid() && v.Kind() == reflect.Interface && !v.IsNil() {
		v = v.Elem()
	}
	if staticallyError && v.IsValid() && v.CanInterface() {
		if err, ok := v.Interface().(error); ok {
			return &Shape{Kind: ShapeOpaque, Opaque: v.Interface(), OpaqueText: ShowError(err)}
		}
	}
	return runtimeShape(v, depth)
}

func lookupShowMeta(t reflect.Type) (showMeta, bool) {
	m, ok := showTypes.Load(showTypeKey(t))
	if !ok {
		return showMeta{}, false
	}
	return m.(showMeta), true
}

func opaqueNamedSliceType(t reflect.Type) bool {
	return t.Name() != "" && !(t.PkgPath() == "github.com/podhmo/gom/stdlib/list" && (strings.HasPrefix(t.Name(), "List") || strings.HasPrefix(t.Name(), "View")))
}

func runtimeScalarShape(v reflect.Value) (*Shape, bool) {
	out := &Shape{}
	if !fillRuntimeScalarShape(v, out) {
		return nil, false
	}
	return out, true
}

func fillRuntimeScalarShape(v reflect.Value, out *Shape) bool {
	*out = Shape{}
	switch v.Kind() {
	case reflect.Bool:
		out.Kind, out.Bool = ShapeBool, v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		out.Kind, out.Int = ShapeInt, v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		out.Kind, out.Int, out.Unsigned = ShapeInt, int64(v.Uint()), true
	case reflect.Float32:
		out.Kind, out.Float, out.FloatWidth = ShapeFloat, v.Float(), 32
	case reflect.Float64:
		out.Kind, out.Float, out.FloatWidth = ShapeFloat, v.Float(), 64
	case reflect.String:
		out.Kind, out.String = ShapeString, v.String()
	default:
		return false
	}
	return true
}

// runtimeSliceShape converts a slice representation without consulting
// its named type's show metadata. One-field defined records lower to
// their field representation, so this is the metadata-recursion escape
// hatch for a slice-backed defined value.
func runtimeSliceShape(v reflect.Value, depth int) *Shape {
	// Keep the sequence lazy: the renderer pulls elements in order, so a
	// large reflected list does not first become a complete tree of Shape
	// values. v is immutable as a reflect.Value handle; rendering shapes is
	// expected immediately after construction by the runtime display entry
	// points, before user code can mutate the underlying slice.
	var scalarScratch Shape
	return &Shape{
		Kind:    ShapeList,
		elemLen: v.Len(),
		elemAt: func(i int) *Shape {
			iv := v.Index(i)
			if depth+1 > 64 {
				scalarScratch = Shape{Kind: ShapeInvalid, InvalidText: "<cycle>"}
				return &scalarScratch
			}
			// Scalar elements are immutable terminal data, so they can use
			// the sequence's borrowed scratch slot instead of allocating one
			// Shape per rendered element. Composite children still get their
			// own shape because rendering may recurse into them.
			if iv.Type().Name() == "" && fillRuntimeScalarShape(iv, &scalarScratch) {
				return &scalarScratch
			}
			return runtimeShape(iv, depth+1)
		},
	}
}

func convertRuntimeValue(v reflect.Value, target reflect.Type) (out reflect.Value, ok bool) {
	defer func() {
		if recover() != nil {
			out, ok = reflect.Value{}, false
		}
	}()
	if !v.Type().ConvertibleTo(target) {
		return reflect.Value{}, false
	}
	return v.Convert(target), true
}

func isTupleType(t reflect.Type) bool {
	if t.PkgPath() == "github.com/podhmo/gom/rt" && strings.HasPrefix(t.Name(), "Tuple") {
		return true
	}
	// Tuples wider than Tuple8 lower to an anonymous struct with
	// positional V<N> fields. That anonymous representation is the
	// tuple shape; unregistered named structs stay opaque.
	if t.Kind() != reflect.Struct || t.Name() != "" || t.NumField() < 2 {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Name != "V"+strconv.Itoa(i) {
			return false
		}
	}
	return true
}

func isOptionVariantType(t reflect.Type) bool {
	return t.PkgPath() == "github.com/podhmo/gom/stdlib/option" && strings.HasPrefix(t.Name(), "Option_")
}

func isResultType(t reflect.Type) bool {
	name := t.Name()
	if i := strings.IndexByte(name, '['); i >= 0 {
		name = name[:i]
	}
	return t.PkgPath() == "github.com/podhmo/gom/stdlib/result" && name == "Result"
}

package adapter

import (
	"fmt"
	"reflect"

	gomast "github.com/podhmo/gom/experiments/goast/ast"
	"github.com/podhmo/gom/rt"
	"github.com/podhmo/gom/stdlib/option"
	stdast "go/ast"
)

var (
	gomExprType    = reflect.TypeOf((*gomast.Expr)(nil)).Elem()
	gomStmtType    = reflect.TypeOf((*gomast.Stmt)(nil)).Elem()
	gomSpecType    = reflect.TypeOf((*gomast.Spec)(nil)).Elem()
	gomDeclType    = reflect.TypeOf((*gomast.Decl)(nil)).Elem()
	gomNodeType    = reflect.TypeOf((*gomast.Node)(nil)).Elem()
	optionExprType = reflect.TypeOf((*option.Option[gomast.Expr])(nil)).Elem()
	optionStmtType = reflect.TypeOf((*option.Option[gomast.Stmt])(nil)).Elem()

	goExprVariants       = reverseVariantsFor(gomExprType)
	goStmtVariants       = reverseVariantsFor(gomStmtType)
	goSpecVariants       = reverseVariantsFor(gomSpecType)
	goDeclVariants       = reverseVariantsFor(gomDeclType)
	goDirectNodeVariants = reverseVariantsFor(gomNodeType)
)

// reverseVariantsFor derives the Go concrete struct -> Gom variant mapping
// from compiler-generated ADT metadata and structTargets. structTargets stays
// handwritten because it is the domain mapping between Gom node structs and
// go/ast node structs; the variant enumeration itself is compiler-owned data.
func reverseVariantsFor(owner reflect.Type) map[reflect.Type]rt.ADTVariant {
	meta, ok := rt.LookupADT(owner)
	if !ok {
		return nil
	}
	out := map[reflect.Type]rt.ADTVariant{}
	for _, variant := range meta.Variants {
		if variant.Construct == nil || len(variant.Fields) != 1 {
			continue
		}
		payloadType := variant.Fields[0].Type
		if payloadType.Kind() != reflect.Pointer {
			continue
		}
		goStruct, ok := structTargets[payloadType.Elem()]
		if !ok {
			continue
		}
		out[reflect.PointerTo(goStruct)] = variant
	}
	return out
}

func nilLike(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func:
		return v.IsNil()
	default:
		return false
	}
}

func unwrapInterface(v reflect.Value) reflect.Value {
	for v.IsValid() && v.Kind() == reflect.Interface {
		if v.IsNil() {
			return reflect.Value{}
		}
		v = v.Elem()
	}
	return v
}

func optionConstructor(target reflect.Type, name string) (rt.ADTVariant, bool) {
	meta, ok := rt.LookupADT(target)
	if !ok {
		return rt.ADTVariant{}, false
	}
	for _, variant := range meta.Variants {
		if variant.Name == name {
			return variant, variant.Construct != nil
		}
	}
	return rt.ADTVariant{}, false
}

func constructOption(target reflect.Type, name string, args ...any) (reflect.Value, error) {
	variant, ok := optionConstructor(target, name)
	if !ok {
		return reflect.Value{}, fmt.Errorf("no constructable %s variant for %s", name, target)
	}
	return reflect.ValueOf(variant.Construct(args...)), nil
}

func noneOption(target reflect.Type) (reflect.Value, error) {
	return constructOption(target, "None")
}

func someOption(src reflect.Value, target reflect.Type) (reflect.Value, error) {
	variant, ok := optionConstructor(target, "Some")
	if !ok {
		return reflect.Value{}, fmt.Errorf("no constructable Some variant for %s", target)
	}
	if len(variant.Fields) != 1 {
		return reflect.Value{}, fmt.Errorf("option variant %s for %s has %d fields", variant.Name, target, len(variant.Fields))
	}
	v, err := convertFromGoValue(src, variant.Fields[0].Type)
	if err != nil {
		return reflect.Value{}, err
	}
	return reflect.ValueOf(variant.Construct(v.Interface())), nil
}

func variantFor(src reflect.Value, target reflect.Type) (rt.ADTVariant, bool) {
	if nilLike(src) {
		return rt.ADTVariant{}, false
	}
	u := unwrapInterface(src)
	if !u.IsValid() {
		return rt.ADTVariant{}, false
	}
	switch target {
	case gomExprType:
		t, ok := goExprVariants[u.Type()]
		return t, ok
	case gomStmtType:
		t, ok := goStmtVariants[u.Type()]
		return t, ok
	case gomSpecType:
		t, ok := goSpecVariants[u.Type()]
		return t, ok
	case gomDeclType:
		t, ok := goDeclVariants[u.Type()]
		return t, ok
	default:
		return rt.ADTVariant{}, false
	}
}

func constructVariant(variant rt.ADTVariant, payload reflect.Value) (reflect.Value, error) {
	if variant.Construct == nil {
		return reflect.Value{}, fmt.Errorf("gom AST variant %s has no constructor metadata", variant.Name)
	}
	return reflect.ValueOf(variant.Construct(payload.Interface())), nil
}

func convertInterface(src reflect.Value, target reflect.Type) (reflect.Value, error) {
	u := unwrapInterface(src)
	variant, ok := variantFor(src, target)
	if !ok {
		return reflect.Value{}, fmt.Errorf("no gom AST variant for %s as %s", u.Type(), target)
	}
	if len(variant.Fields) != 1 {
		return reflect.Value{}, fmt.Errorf("gom AST variant %s has %d fields", variant.Name, len(variant.Fields))
	}
	payload, err := convertFromGoValue(u, variant.Fields[0].Type)
	if err != nil {
		return reflect.Value{}, err
	}
	return constructVariant(variant, payload)
}

func convertFromGoValue(src reflect.Value, target reflect.Type) (reflect.Value, error) {
	if target == optionExprType || target == optionStmtType {
		if nilLike(src) {
			return noneOption(target)
		}
		return someOption(src, target)
	}
	if nilLike(src) {
		return reflect.Zero(target), nil
	}
	if target.Kind() == reflect.Interface {
		return convertInterface(src, target)
	}
	u := unwrapInterface(src)
	if target.Kind() == reflect.Pointer {
		if u.Kind() != reflect.Pointer || u.IsNil() {
			return reflect.Zero(target), nil
		}
		out := reflect.New(target.Elem())
		if err := copyGoStruct(u.Elem(), out.Elem()); err != nil {
			return reflect.Value{}, err
		}
		return out, nil
	}
	if target.Kind() == reflect.Slice {
		if u.Kind() != reflect.Slice || u.IsNil() {
			return reflect.Zero(target), nil
		}
		out := reflect.MakeSlice(target, u.Len(), u.Len())
		for i := 0; i < u.Len(); i++ {
			x, err := convertFromGoValue(u.Index(i), target.Elem())
			if err != nil {
				return reflect.Value{}, err
			}
			out.Index(i).Set(x)
		}
		return out, nil
	}
	if target.Kind() == reflect.Struct && u.Kind() == reflect.Struct {
		out := reflect.New(target).Elem()
		if err := copyGoStruct(u, out); err != nil {
			return reflect.Value{}, err
		}
		return out, nil
	}
	if u.Type().ConvertibleTo(target) {
		return u.Convert(target), nil
	}
	return reflect.Value{}, fmt.Errorf("cannot convert %s to %s", u.Type(), target)
}

func copyGoStruct(src, dst reflect.Value) error {
	for i := 0; i < dst.NumField(); i++ {
		field := dst.Type().Field(i)
		if field.PkgPath != "" {
			continue
		}
		// Object resolution is intentionally outside this syntax-tree adapter.
		if field.Name == "Obj" || field.Name == "Scope" || field.Name == "Unresolved" {
			continue
		}
		sf := src.FieldByName(field.Name)
		if !sf.IsValid() {
			continue
		}
		v, err := convertFromGoValue(sf, field.Type)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", src.Type(), field.Name, err)
		}
		dst.Field(i).Set(v)
	}
	return nil
}

func convertDirectNode(src reflect.Value) (reflect.Value, bool, error) {
	u := unwrapInterface(src)
	variant, ok := goDirectNodeVariants[u.Type()]
	if !ok {
		return reflect.Value{}, false, nil
	}
	if len(variant.Fields) != 1 {
		return reflect.Value{}, true, fmt.Errorf("gom AST variant %s has %d fields", variant.Name, len(variant.Fields))
	}
	payload, err := convertFromGoValue(u, variant.Fields[0].Type)
	if err != nil {
		return reflect.Value{}, true, err
	}
	wrapper, err := constructVariant(variant, payload)
	return wrapper, true, err
}

// FromGoNode converts a go/ast syntax node into the corresponding core node.
// Object-resolution fields are not copied; the adapter is for syntax trees.
func FromGoNode(node stdast.Node) (gomast.Node, error) {
	if node == nil {
		return nil, nil
	}
	src := reflect.ValueOf(node)
	if converted, ok, err := convertDirectNode(src); ok || err != nil {
		if err != nil {
			return nil, err
		}
		return converted.Interface().(gomast.Node), nil
	}
	u := unwrapInterface(src)
	if _, ok := goExprVariants[u.Type()]; ok {
		v, err := convertFromGoValue(u, gomExprType)
		if err != nil {
			return nil, err
		}
		return gomast.Node_NodeExpr{V0: v.Interface().(gomast.Expr)}, nil
	}
	if _, ok := goStmtVariants[u.Type()]; ok {
		v, err := convertFromGoValue(u, gomStmtType)
		if err != nil {
			return nil, err
		}
		return gomast.Node_NodeStmt{V0: v.Interface().(gomast.Stmt)}, nil
	}
	if _, ok := goSpecVariants[u.Type()]; ok {
		v, err := convertFromGoValue(u, gomSpecType)
		if err != nil {
			return nil, err
		}
		return gomast.Node_NodeSpec{V0: v.Interface().(gomast.Spec)}, nil
	}
	if _, ok := goDeclVariants[u.Type()]; ok {
		v, err := convertFromGoValue(u, gomDeclType)
		if err != nil {
			return nil, err
		}
		return gomast.Node_NodeDecl{V0: v.Interface().(gomast.Decl)}, nil
	}
	return nil, fmt.Errorf("no gom AST node conversion for %T", node)
}

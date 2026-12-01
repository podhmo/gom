// Package adapter converts the idiomatic Gom AST core to go/ast values.
// It is deliberately reflection-based: object-shape adaptation belongs at the
// Go boundary rather than in the Gom core.
package adapter

import (
	"fmt"
	gomast "github.com/podhmo/gom/experiments/goast/ast"
	stdast "go/ast"
	"reflect"
	"strings"
)

var structTargets = map[reflect.Type]reflect.Type{
	reflect.TypeOf(gomast.Comment{}):        reflect.TypeOf(stdast.Comment{}),
	reflect.TypeOf(gomast.CommentGroup{}):   reflect.TypeOf(stdast.CommentGroup{}),
	reflect.TypeOf(gomast.Field{}):          reflect.TypeOf(stdast.Field{}),
	reflect.TypeOf(gomast.FieldList{}):      reflect.TypeOf(stdast.FieldList{}),
	reflect.TypeOf(gomast.BadExpr{}):        reflect.TypeOf(stdast.BadExpr{}),
	reflect.TypeOf(gomast.Ident{}):          reflect.TypeOf(stdast.Ident{}),
	reflect.TypeOf(gomast.Ellipsis{}):       reflect.TypeOf(stdast.Ellipsis{}),
	reflect.TypeOf(gomast.BasicLit{}):       reflect.TypeOf(stdast.BasicLit{}),
	reflect.TypeOf(gomast.FuncLit{}):        reflect.TypeOf(stdast.FuncLit{}),
	reflect.TypeOf(gomast.CompositeLit{}):   reflect.TypeOf(stdast.CompositeLit{}),
	reflect.TypeOf(gomast.ParenExpr{}):      reflect.TypeOf(stdast.ParenExpr{}),
	reflect.TypeOf(gomast.SelectorExpr{}):   reflect.TypeOf(stdast.SelectorExpr{}),
	reflect.TypeOf(gomast.IndexExpr{}):      reflect.TypeOf(stdast.IndexExpr{}),
	reflect.TypeOf(gomast.IndexListExpr{}):  reflect.TypeOf(stdast.IndexListExpr{}),
	reflect.TypeOf(gomast.SliceExpr{}):      reflect.TypeOf(stdast.SliceExpr{}),
	reflect.TypeOf(gomast.TypeAssertExpr{}): reflect.TypeOf(stdast.TypeAssertExpr{}),
	reflect.TypeOf(gomast.CallExpr{}):       reflect.TypeOf(stdast.CallExpr{}),
	reflect.TypeOf(gomast.StarExpr{}):       reflect.TypeOf(stdast.StarExpr{}),
	reflect.TypeOf(gomast.UnaryExpr{}):      reflect.TypeOf(stdast.UnaryExpr{}),
	reflect.TypeOf(gomast.BinaryExpr{}):     reflect.TypeOf(stdast.BinaryExpr{}),
	reflect.TypeOf(gomast.KeyValueExpr{}):   reflect.TypeOf(stdast.KeyValueExpr{}),
	reflect.TypeOf(gomast.ArrayType{}):      reflect.TypeOf(stdast.ArrayType{}),
	reflect.TypeOf(gomast.StructType{}):     reflect.TypeOf(stdast.StructType{}),
	reflect.TypeOf(gomast.FuncType{}):       reflect.TypeOf(stdast.FuncType{}),
	reflect.TypeOf(gomast.InterfaceType{}):  reflect.TypeOf(stdast.InterfaceType{}),
	reflect.TypeOf(gomast.MapType{}):        reflect.TypeOf(stdast.MapType{}),
	reflect.TypeOf(gomast.ChanType{}):       reflect.TypeOf(stdast.ChanType{}),
	reflect.TypeOf(gomast.BadStmt{}):        reflect.TypeOf(stdast.BadStmt{}),
	reflect.TypeOf(gomast.DeclStmt{}):       reflect.TypeOf(stdast.DeclStmt{}),
	reflect.TypeOf(gomast.EmptyStmt{}):      reflect.TypeOf(stdast.EmptyStmt{}),
	reflect.TypeOf(gomast.LabeledStmt{}):    reflect.TypeOf(stdast.LabeledStmt{}),
	reflect.TypeOf(gomast.ExprStmt{}):       reflect.TypeOf(stdast.ExprStmt{}),
	reflect.TypeOf(gomast.SendStmt{}):       reflect.TypeOf(stdast.SendStmt{}),
	reflect.TypeOf(gomast.IncDecStmt{}):     reflect.TypeOf(stdast.IncDecStmt{}),
	reflect.TypeOf(gomast.AssignStmt{}):     reflect.TypeOf(stdast.AssignStmt{}),
	reflect.TypeOf(gomast.GoStmt{}):         reflect.TypeOf(stdast.GoStmt{}),
	reflect.TypeOf(gomast.DeferStmt{}):      reflect.TypeOf(stdast.DeferStmt{}),
	reflect.TypeOf(gomast.ReturnStmt{}):     reflect.TypeOf(stdast.ReturnStmt{}),
	reflect.TypeOf(gomast.BranchStmt{}):     reflect.TypeOf(stdast.BranchStmt{}),
	reflect.TypeOf(gomast.BlockStmt{}):      reflect.TypeOf(stdast.BlockStmt{}),
	reflect.TypeOf(gomast.IfStmt{}):         reflect.TypeOf(stdast.IfStmt{}),
	reflect.TypeOf(gomast.CaseClause{}):     reflect.TypeOf(stdast.CaseClause{}),
	reflect.TypeOf(gomast.SwitchStmt{}):     reflect.TypeOf(stdast.SwitchStmt{}),
	reflect.TypeOf(gomast.TypeSwitchStmt{}): reflect.TypeOf(stdast.TypeSwitchStmt{}),
	reflect.TypeOf(gomast.CommClause{}):     reflect.TypeOf(stdast.CommClause{}),
	reflect.TypeOf(gomast.SelectStmt{}):     reflect.TypeOf(stdast.SelectStmt{}),
	reflect.TypeOf(gomast.ForStmt{}):        reflect.TypeOf(stdast.ForStmt{}),
	reflect.TypeOf(gomast.RangeStmt{}):      reflect.TypeOf(stdast.RangeStmt{}),
	reflect.TypeOf(gomast.ImportSpec{}):     reflect.TypeOf(stdast.ImportSpec{}),
	reflect.TypeOf(gomast.ValueSpec{}):      reflect.TypeOf(stdast.ValueSpec{}),
	reflect.TypeOf(gomast.TypeSpec{}):       reflect.TypeOf(stdast.TypeSpec{}),
	reflect.TypeOf(gomast.BadDecl{}):        reflect.TypeOf(stdast.BadDecl{}),
	reflect.TypeOf(gomast.GenDecl{}):        reflect.TypeOf(stdast.GenDecl{}),
	reflect.TypeOf(gomast.FuncDecl{}):       reflect.TypeOf(stdast.FuncDecl{}),
	reflect.TypeOf(gomast.File{}):           reflect.TypeOf(stdast.File{}),
}

var nodeType = reflect.TypeOf((*stdast.Node)(nil)).Elem()

func unwrap(v reflect.Value) (reflect.Value, bool) {
	for {
		if !v.IsValid() {
			return reflect.Value{}, true
		}
		if v.Kind() == reflect.Interface {
			if v.IsNil() {
				return reflect.Value{}, true
			}
			v = v.Elem()
			continue
		}
		if v.Kind() == reflect.Struct {
			t := v.Type()
			if strings.HasPrefix(t.Name(), "Option_None") {
				return reflect.Value{}, true
			}
			if t.NumField() == 1 && t.Field(0).Name == "V0" {
				v = v.Field(0)
				continue
			}
		}
		return v, false
	}
}

func targetFor(src reflect.Type) (reflect.Type, bool) {
	if src.Kind() == reflect.Pointer {
		src = src.Elem()
	}
	t, ok := structTargets[src]
	if !ok {
		return nil, false
	}
	return reflect.PointerTo(t), true
}

func convertValue(src reflect.Value, target reflect.Type) (reflect.Value, error) {
	uv, isNil := unwrap(src)
	if isNil {
		return reflect.Zero(target), nil
	}
	if target.Kind() == reflect.Interface {
		ct, ok := targetFor(uv.Type())
		if !ok {
			return reflect.Value{}, fmt.Errorf("no go/ast target for %s", uv.Type())
		}
		return convertValue(uv, ct)
	}
	if target.Kind() == reflect.Pointer {
		if uv.Kind() != reflect.Pointer || uv.IsNil() {
			return reflect.Zero(target), nil
		}
		out := reflect.New(target.Elem())
		if err := copyStruct(uv.Elem(), out.Elem()); err != nil {
			return reflect.Value{}, err
		}
		return out, nil
	}
	if target.Kind() == reflect.Slice {
		if uv.Kind() != reflect.Slice || uv.IsNil() {
			return reflect.Zero(target), nil
		}
		out := reflect.MakeSlice(target, uv.Len(), uv.Len())
		for i := 0; i < uv.Len(); i++ {
			x, err := convertValue(uv.Index(i), target.Elem())
			if err != nil {
				return reflect.Value{}, err
			}
			out.Index(i).Set(x)
		}
		return out, nil
	}
	if uv.Type().ConvertibleTo(target) {
		return uv.Convert(target), nil
	}
	return reflect.Value{}, fmt.Errorf("cannot convert %s to %s", uv.Type(), target)
}

func copyStruct(src, dst reflect.Value) error {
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
		v, err := convertValue(sf, field.Type)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", src.Type(), field.Name, err)
		}
		dst.Field(i).Set(v)
	}
	return nil
}

// ToGoNode converts any core AST node into the corresponding go/ast node.
// Object-resolution fields are not copied; the adapter is for syntax trees.
func ToGoNode(node gomast.Node) (stdast.Node, error) {
	v, err := convertValue(reflect.ValueOf(node), nodeType)
	if err != nil {
		return nil, err
	}
	if !v.IsValid() || (v.Kind() == reflect.Interface && v.IsNil()) {
		return nil, nil
	}
	n, ok := v.Interface().(stdast.Node)
	if !ok {
		return nil, fmt.Errorf("converted %T does not implement ast.Node", v.Interface())
	}
	return n, nil
}

// ToGoExpr converts a core expression into go/ast.Expr.
func ToGoExpr(expr gomast.Expr) (stdast.Expr, error) {
	n, err := ToGoNode(gomast.Node_NodeExpr{V0: expr})
	if err != nil {
		return nil, err
	}
	e, ok := n.(stdast.Expr)
	if !ok {
		return nil, fmt.Errorf("converted %T does not implement ast.Expr", n)
	}
	return e, nil
}

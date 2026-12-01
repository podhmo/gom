package adapter

import (
	"fmt"
	"reflect"

	gomast "github.com/podhmo/gom/experiments/goast/ast"
	"github.com/podhmo/gom/stdlib/option"
	stdast "go/ast"
)

var goExprVariants = map[reflect.Type]reflect.Type{
	reflect.TypeOf((*stdast.BadExpr)(nil)):        reflect.TypeOf(gomast.Expr_ExprBad{}),
	reflect.TypeOf((*stdast.Ident)(nil)):          reflect.TypeOf(gomast.Expr_ExprIdent{}),
	reflect.TypeOf((*stdast.Ellipsis)(nil)):       reflect.TypeOf(gomast.Expr_ExprEllipsis{}),
	reflect.TypeOf((*stdast.BasicLit)(nil)):       reflect.TypeOf(gomast.Expr_ExprBasicLit{}),
	reflect.TypeOf((*stdast.FuncLit)(nil)):        reflect.TypeOf(gomast.Expr_ExprFuncLit{}),
	reflect.TypeOf((*stdast.CompositeLit)(nil)):   reflect.TypeOf(gomast.Expr_ExprCompositeLit{}),
	reflect.TypeOf((*stdast.ParenExpr)(nil)):      reflect.TypeOf(gomast.Expr_ExprParen{}),
	reflect.TypeOf((*stdast.SelectorExpr)(nil)):   reflect.TypeOf(gomast.Expr_ExprSelector{}),
	reflect.TypeOf((*stdast.IndexExpr)(nil)):      reflect.TypeOf(gomast.Expr_ExprIndex{}),
	reflect.TypeOf((*stdast.IndexListExpr)(nil)):  reflect.TypeOf(gomast.Expr_ExprIndexList{}),
	reflect.TypeOf((*stdast.SliceExpr)(nil)):      reflect.TypeOf(gomast.Expr_ExprSlice{}),
	reflect.TypeOf((*stdast.TypeAssertExpr)(nil)): reflect.TypeOf(gomast.Expr_ExprTypeAssert{}),
	reflect.TypeOf((*stdast.CallExpr)(nil)):       reflect.TypeOf(gomast.Expr_ExprCall{}),
	reflect.TypeOf((*stdast.StarExpr)(nil)):       reflect.TypeOf(gomast.Expr_ExprStar{}),
	reflect.TypeOf((*stdast.UnaryExpr)(nil)):      reflect.TypeOf(gomast.Expr_ExprUnary{}),
	reflect.TypeOf((*stdast.BinaryExpr)(nil)):     reflect.TypeOf(gomast.Expr_ExprBinary{}),
	reflect.TypeOf((*stdast.KeyValueExpr)(nil)):   reflect.TypeOf(gomast.Expr_ExprKeyValue{}),
	reflect.TypeOf((*stdast.ArrayType)(nil)):      reflect.TypeOf(gomast.Expr_ExprArrayType{}),
	reflect.TypeOf((*stdast.StructType)(nil)):     reflect.TypeOf(gomast.Expr_ExprStructType{}),
	reflect.TypeOf((*stdast.FuncType)(nil)):       reflect.TypeOf(gomast.Expr_ExprFuncType{}),
	reflect.TypeOf((*stdast.InterfaceType)(nil)):  reflect.TypeOf(gomast.Expr_ExprInterfaceType{}),
	reflect.TypeOf((*stdast.MapType)(nil)):        reflect.TypeOf(gomast.Expr_ExprMapType{}),
	reflect.TypeOf((*stdast.ChanType)(nil)):       reflect.TypeOf(gomast.Expr_ExprChanType{}),
}

var goStmtVariants = map[reflect.Type]reflect.Type{
	reflect.TypeOf((*stdast.BadStmt)(nil)):        reflect.TypeOf(gomast.Stmt_StmtBad{}),
	reflect.TypeOf((*stdast.DeclStmt)(nil)):       reflect.TypeOf(gomast.Stmt_StmtDeclStmt{}),
	reflect.TypeOf((*stdast.EmptyStmt)(nil)):      reflect.TypeOf(gomast.Stmt_StmtEmpty{}),
	reflect.TypeOf((*stdast.LabeledStmt)(nil)):    reflect.TypeOf(gomast.Stmt_StmtLabeled{}),
	reflect.TypeOf((*stdast.ExprStmt)(nil)):       reflect.TypeOf(gomast.Stmt_StmtExprStmt{}),
	reflect.TypeOf((*stdast.SendStmt)(nil)):       reflect.TypeOf(gomast.Stmt_StmtSend{}),
	reflect.TypeOf((*stdast.IncDecStmt)(nil)):     reflect.TypeOf(gomast.Stmt_StmtIncDec{}),
	reflect.TypeOf((*stdast.AssignStmt)(nil)):     reflect.TypeOf(gomast.Stmt_StmtAssign{}),
	reflect.TypeOf((*stdast.GoStmt)(nil)):         reflect.TypeOf(gomast.Stmt_StmtGo{}),
	reflect.TypeOf((*stdast.DeferStmt)(nil)):      reflect.TypeOf(gomast.Stmt_StmtDefer{}),
	reflect.TypeOf((*stdast.ReturnStmt)(nil)):     reflect.TypeOf(gomast.Stmt_StmtReturn{}),
	reflect.TypeOf((*stdast.BranchStmt)(nil)):     reflect.TypeOf(gomast.Stmt_StmtBranch{}),
	reflect.TypeOf((*stdast.BlockStmt)(nil)):      reflect.TypeOf(gomast.Stmt_StmtBlock{}),
	reflect.TypeOf((*stdast.IfStmt)(nil)):         reflect.TypeOf(gomast.Stmt_StmtIf{}),
	reflect.TypeOf((*stdast.CaseClause)(nil)):     reflect.TypeOf(gomast.Stmt_StmtCaseClause{}),
	reflect.TypeOf((*stdast.SwitchStmt)(nil)):     reflect.TypeOf(gomast.Stmt_StmtSwitch{}),
	reflect.TypeOf((*stdast.TypeSwitchStmt)(nil)): reflect.TypeOf(gomast.Stmt_StmtTypeSwitch{}),
	reflect.TypeOf((*stdast.CommClause)(nil)):     reflect.TypeOf(gomast.Stmt_StmtCommClause{}),
	reflect.TypeOf((*stdast.SelectStmt)(nil)):     reflect.TypeOf(gomast.Stmt_StmtSelect{}),
	reflect.TypeOf((*stdast.ForStmt)(nil)):        reflect.TypeOf(gomast.Stmt_StmtFor{}),
	reflect.TypeOf((*stdast.RangeStmt)(nil)):      reflect.TypeOf(gomast.Stmt_StmtRange{}),
}

var goSpecVariants = map[reflect.Type]reflect.Type{
	reflect.TypeOf((*stdast.ImportSpec)(nil)): reflect.TypeOf(gomast.Spec_SpecImport{}),
	reflect.TypeOf((*stdast.ValueSpec)(nil)):  reflect.TypeOf(gomast.Spec_SpecValue{}),
	reflect.TypeOf((*stdast.TypeSpec)(nil)):   reflect.TypeOf(gomast.Spec_SpecType{}),
}

var goDeclVariants = map[reflect.Type]reflect.Type{
	reflect.TypeOf((*stdast.BadDecl)(nil)):  reflect.TypeOf(gomast.Decl_DeclBad{}),
	reflect.TypeOf((*stdast.GenDecl)(nil)):  reflect.TypeOf(gomast.Decl_DeclGen{}),
	reflect.TypeOf((*stdast.FuncDecl)(nil)): reflect.TypeOf(gomast.Decl_DeclFunc{}),
}

var goDirectNodeVariants = map[reflect.Type]reflect.Type{
	reflect.TypeOf((*stdast.Comment)(nil)):      reflect.TypeOf(gomast.Node_NodeComment{}),
	reflect.TypeOf((*stdast.CommentGroup)(nil)): reflect.TypeOf(gomast.Node_NodeCommentGroup{}),
	reflect.TypeOf((*stdast.Field)(nil)):        reflect.TypeOf(gomast.Node_NodeField{}),
	reflect.TypeOf((*stdast.FieldList)(nil)):    reflect.TypeOf(gomast.Node_NodeFieldList{}),
	reflect.TypeOf((*stdast.File)(nil)):         reflect.TypeOf(gomast.Node_NodeFile{}),
}

var (
	gomExprType    = reflect.TypeOf((*gomast.Expr)(nil)).Elem()
	gomStmtType    = reflect.TypeOf((*gomast.Stmt)(nil)).Elem()
	gomSpecType    = reflect.TypeOf((*gomast.Spec)(nil)).Elem()
	gomDeclType    = reflect.TypeOf((*gomast.Decl)(nil)).Elem()
	optionExprType = reflect.TypeOf((*option.Option[gomast.Expr])(nil)).Elem()
	optionStmtType = reflect.TypeOf((*option.Option[gomast.Stmt])(nil)).Elem()
)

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

func noneOption(target reflect.Type) reflect.Value {
	switch target {
	case optionExprType:
		return reflect.ValueOf(option.Option_None[gomast.Expr]{})
	case optionStmtType:
		return reflect.ValueOf(option.Option_None[gomast.Stmt]{})
	default:
		return reflect.Zero(target)
	}
}

func someOption(src reflect.Value, target reflect.Type) (reflect.Value, error) {
	switch target {
	case optionExprType:
		v, err := convertFromGoValue(src, gomExprType)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(option.Option_Some[gomast.Expr]{V0: v.Interface().(gomast.Expr)}), nil
	case optionStmtType:
		v, err := convertFromGoValue(src, gomStmtType)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(option.Option_Some[gomast.Stmt]{V0: v.Interface().(gomast.Stmt)}), nil
	default:
		return reflect.Value{}, fmt.Errorf("not an option type: %s", target)
	}
}

func variantFor(src reflect.Value, target reflect.Type) (reflect.Type, bool) {
	if nilLike(src) {
		return nil, false
	}
	u := unwrapInterface(src)
	if !u.IsValid() {
		return nil, false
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
		return nil, false
	}
}

func convertInterface(src reflect.Value, target reflect.Type) (reflect.Value, error) {
	u := unwrapInterface(src)
	wrapperType, ok := variantFor(src, target)
	if !ok {
		return reflect.Value{}, fmt.Errorf("no gom AST variant for %s as %s", u.Type(), target)
	}
	payload, err := convertFromGoValue(u, wrapperType.Field(0).Type)
	if err != nil {
		return reflect.Value{}, err
	}
	wrapper := reflect.New(wrapperType).Elem()
	wrapper.Field(0).Set(payload)
	return wrapper, nil
}

func convertFromGoValue(src reflect.Value, target reflect.Type) (reflect.Value, error) {
	if target == optionExprType || target == optionStmtType {
		if nilLike(src) {
			return noneOption(target), nil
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
	wrapperType, ok := goDirectNodeVariants[u.Type()]
	if !ok {
		return reflect.Value{}, false, nil
	}
	payload, err := convertFromGoValue(u, wrapperType.Field(0).Type)
	if err != nil {
		return reflect.Value{}, true, err
	}
	wrapper := reflect.New(wrapperType).Elem()
	wrapper.Field(0).Set(payload)
	return wrapper, true, nil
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

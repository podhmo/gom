//go:build goastcompat

package ast

import (
	"errors"
	"go/token"
	"iter"

	"github.com/podhmo/gom/stdlib/option"
)

// Scope is the go/ast-compatible name for the Gom implementation type.
// The implementation type is named AstScope because Scope is a builtin in Gom.
type Scope = AstScope

type Node interface {
	Pos() token.Pos
	End() token.Pos
}

type Expr interface {
	Node
	exprNode()
}

type Stmt interface {
	Node
	stmtNode()
}

type Decl interface {
	Node
	declNode()
}

type Spec interface {
	Node
	specNode()
}

type Visitor interface {
	Visit(Node) Visitor
}

func (*BadExpr) exprNode()        {}
func (*Ident) exprNode()          {}
func (*Ellipsis) exprNode()       {}
func (*BasicLit) exprNode()       {}
func (*FuncLit) exprNode()        {}
func (*CompositeLit) exprNode()   {}
func (*ParenExpr) exprNode()      {}
func (*SelectorExpr) exprNode()   {}
func (*IndexExpr) exprNode()      {}
func (*IndexListExpr) exprNode()  {}
func (*SliceExpr) exprNode()      {}
func (*TypeAssertExpr) exprNode() {}
func (*CallExpr) exprNode()       {}
func (*StarExpr) exprNode()       {}
func (*UnaryExpr) exprNode()      {}
func (*BinaryExpr) exprNode()     {}
func (*KeyValueExpr) exprNode()   {}
func (*ArrayType) exprNode()      {}
func (*StructType) exprNode()     {}
func (*FuncType) exprNode()       {}
func (*InterfaceType) exprNode()  {}
func (*MapType) exprNode()        {}
func (*ChanType) exprNode()       {}
func (*BadStmt) stmtNode()        {}
func (*DeclStmt) stmtNode()       {}
func (*EmptyStmt) stmtNode()      {}
func (*LabeledStmt) stmtNode()    {}
func (*ExprStmt) stmtNode()       {}
func (*SendStmt) stmtNode()       {}
func (*IncDecStmt) stmtNode()     {}
func (*AssignStmt) stmtNode()     {}
func (*GoStmt) stmtNode()         {}
func (*DeferStmt) stmtNode()      {}
func (*ReturnStmt) stmtNode()     {}
func (*BranchStmt) stmtNode()     {}
func (*BlockStmt) stmtNode()      {}
func (*IfStmt) stmtNode()         {}
func (*CaseClause) stmtNode()     {}
func (*SwitchStmt) stmtNode()     {}
func (*TypeSwitchStmt) stmtNode() {}
func (*CommClause) stmtNode()     {}
func (*SelectStmt) stmtNode()     {}
func (*ForStmt) stmtNode()        {}
func (*RangeStmt) stmtNode()      {}
func (*BadDecl) declNode()        {}
func (*GenDecl) declNode()        {}
func (*FuncDecl) declNode()       {}
func (*ImportSpec) specNode()     {}
func (*ValueSpec) specNode()      {}
func (*TypeSpec) specNode()       {}

func nodeVisitor(v Visitor) func(any) any {
	return func(x any) any {
		if x == nil {
			r := v.Visit(nil)
			if r == nil {
				return nil
			}
			return nodeVisitor(r)
		}
		n, ok := x.(Node)
		if !ok {
			return nil
		}
		r := v.Visit(n)
		if r == nil {
			return nil
		}
		return nodeVisitor(r)
	}
}

func Walk(v Visitor, node Node) {
	walk(nodeVisitor(v), node)
}

func Inspect(node Node, f func(Node) bool) {
	inspect(node, func(x any) bool {
		if x == nil {
			return f(nil)
		}
		n, ok := x.(Node)
		return ok && f(n)
	})
}

func Preorder(root Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		var rec func(Node) bool
		rec = func(n Node) bool {
			if n == nil {
				return true
			}
			if !yield(n) {
				return false
			}
			for _, child := range childrenList(n) {
				cn, ok := child.(Node)
				if ok && !rec(cn) {
					return false
				}
			}
			return true
		}
		rec(root)
	}
}

func PreorderStack(root Node, stack []Node, f func(n Node, stack []Node) bool) {
	initial := make([]any, len(stack))
	for i, n := range stack {
		initial[i] = n
	}
	preorderStackAny(root, initial, func(x any, xs []any) bool {
		n, ok := x.(Node)
		if !ok {
			return false
		}
		ns := make([]Node, len(xs))
		for i, v := range xs {
			ns[i], _ = v.(Node)
		}
		return f(n, ns)
	})
}

func NewIdent(name string) *Ident { return newIdent(name) }

func IsExported(name string) bool { return isExported(name) }

func IsGenerated(file *File) bool { return isGenerated(file) }

func Unparen(e Expr) Expr {
	if e == nil {
		return nil
	}
	return unparen(e).(Expr)
}

func NewScope(outer *Scope) *Scope { return newScope(outer) }

func NewObj(kind ObjKind, name string) *Object { return newObj(kind, name) }

type Filter func(string) bool

func FilterDecl(decl Decl, f Filter) bool { return filterDeclGeneral(decl, f) }

func FilterFile(src *File, f Filter) bool { return filterFileGeneral(src, f) }

func FilterPackage(pkg *Package, f Filter) bool { return filterPackageGeneral(pkg, f) }

func FileExports(src *File) bool { return filterFileExported(src) }

func PackageExports(pkg *Package) bool { return filterPackageExported(pkg) }

func ParseDirective(pos token.Pos, c string) (Directive, bool) {
	if some, ok := parseDirectiveImpl(pos, c).(option.Option_Some[Directive]); ok {
		return some.V0, true
	}
	return Directive{}, false
}

func (d *Directive) ParseArgs() ([]DirectiveArg, error) {
	r := parseDirectiveArgs(d)
	if r.IsOk() {
		return []DirectiveArg(r.Value), nil
	}
	return nil, errors.New(r.Error)
}

func MergePackageFiles(pkg *Package, mode MergeMode) *File {
	return mergePackageFilesImpl(pkg, int64(mode))
}

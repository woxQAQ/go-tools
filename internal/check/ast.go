package check

import "go/ast"

// FuncName formats a function or method declaration name, prefixing methods
// with their receiver type (e.g. "(*Service).Update").
func FuncName(decl *ast.FuncDecl) string {
	name := decl.Name.Name
	if decl.Recv != nil && len(decl.Recv.List) > 0 {
		return "(" + receiverName(decl.Recv.List[0].Type) + ")." + name
	}
	return name
}

// Generic receivers display only the type name to keep method names concise.
func receiverName(expr ast.Expr) string {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.StarExpr:
		return "*" + receiverName(expr.X)
	case *ast.IndexExpr:
		return receiverName(expr.X)
	case *ast.IndexListExpr:
		return receiverName(expr.X)
	default:
		return "?"
	}
}

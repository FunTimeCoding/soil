package unclosed_resource

import "go/ast"

func builtHere(e ast.Expr) bool {
	if u, okay := ast.Unparen(e).(*ast.UnaryExpr); okay {
		e = u.X
	}

	_, result := ast.Unparen(e).(*ast.CompositeLit)

	return result
}

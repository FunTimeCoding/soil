package unclosed_resource

import (
	"go/ast"
	"go/token"
)

func producer(
	a *ast.AssignStmt,
	index int,
) ast.Expr {
	if len(a.Rhs) != 1 {
		return nil
	}

	switch v := ast.Unparen(a.Rhs[0]).(type) {
	case *ast.CallExpr:
		return v
	case *ast.IndexExpr, *ast.TypeAssertExpr:
		if index == 0 {
			return v
		}
	case *ast.UnaryExpr:
		if v.Op == token.ARROW && index == 0 {
			return v
		}
	}

	return nil
}

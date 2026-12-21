package unclosed_resource

import "go/ast"

func directCalls(statement ast.Stmt) []*ast.CallExpr {
	var result []*ast.CallExpr
	ast.Inspect(
		statement,
		func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.BlockStmt, *ast.FuncLit, *ast.CaseClause, *ast.CommClause:
				return false
			case *ast.CallExpr:
				result = append(result, v)
			}

			return true
		},
	)

	return result
}

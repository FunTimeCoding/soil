package unclosed_resource

import "go/ast"

func startsGoroutine(body *ast.BlockStmt) bool {
	var result bool
	ast.Inspect(
		body,
		func(n ast.Node) bool {
			if _, okay := n.(*ast.GoStmt); okay {
				result = true
			}

			return !result
		},
	)

	return result
}

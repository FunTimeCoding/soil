package unclosed_resource

import "go/ast"

func enclosingPath(
	root ast.Node,
	target ast.Node,
) []ast.Node {
	var stack []ast.Node
	var result []ast.Node
	ast.Inspect(
		root,
		func(n ast.Node) bool {
			if result != nil {
				return false
			}

			if n == nil {
				stack = stack[:len(stack)-1]

				return true
			}

			stack = append(stack, n)

			if n == target {
				result = append([]ast.Node{}, stack...)

				return false
			}

			return true
		},
	)

	return result
}

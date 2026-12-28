package scan

import "go/ast"

func handsOver(
	f *ast.File,
	name string,
) bool {
	found := false
	ast.Inspect(
		f,
		func(n ast.Node) bool {
			if found {
				return false
			}

			c, okay := n.(*ast.CallExpr)

			if !okay {
				return true
			}

			m, okay := c.Fun.(*ast.SelectorExpr)

			if okay && m.Sel.Name == name && len(c.Args) > 0 {
				found = true
			}

			return true
		},
	)

	return found
}

package scan

import (
	"go/ast"
	"slices"
)

func passesName(
	f *ast.File,
	receiver string,
	name string,
	names []string,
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

			if !okay || m.Sel.Name != name {
				return true
			}

			if i, okay := m.X.(*ast.Ident); receiver != "" &&
				(!okay || i.Name != receiver) {
				return true
			}

			for _, a := range c.Args {
				if i, okay := a.(*ast.Ident); okay &&
					slices.Contains(names, i.Name) {
					found = true
				}
			}

			return true
		},
	)

	return found
}

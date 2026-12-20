package symbol

import (
	"go/ast"
	"go/token"
)

func interfaceMethodField(
	file *ast.File,
	position token.Pos,
) *ast.Field {
	if file == nil {
		return nil
	}

	var result *ast.Field
	ast.Inspect(
		file,
		func(n ast.Node) bool {
			i, okay := n.(*ast.InterfaceType)

			if !okay || result != nil {
				return result == nil
			}

			for _, field := range i.Methods.List {
				for _, name := range field.Names {
					if name.Pos() == position {
						result = field
					}
				}
			}

			return true
		},
	)

	return result
}

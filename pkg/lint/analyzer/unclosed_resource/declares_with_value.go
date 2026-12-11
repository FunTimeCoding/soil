package unclosed_resource

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func declaresWithValue(
	p *packages.Package,
	body *ast.BlockStmt,
	o *types.Var,
) bool {
	var result bool
	ast.Inspect(
		body,
		func(n ast.Node) bool {
			v, okay := n.(*ast.ValueSpec)

			if !okay || len(v.Values) == 0 {
				return !result
			}

			for _, name := range v.Names {
				if p.TypesInfo.Defs[name] == o {
					result = true
				}
			}

			return !result
		},
	)

	return result
}

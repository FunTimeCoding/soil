package unclosed_resource

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func assignedValues(
	p *packages.Package,
	body *ast.BlockStmt,
	o *types.Var,
) ([]ast.Expr, bool) {
	var result []ast.Expr
	complete := true
	ast.Inspect(
		body,
		func(n ast.Node) bool {
			a, okay := n.(*ast.AssignStmt)

			if !okay {
				return true
			}

			for i, l := range a.Lhs {
				i2, isIdent := l.(*ast.Ident)

				if !isIdent || (p.TypesInfo.Defs[i2] != o && p.TypesInfo.Uses[i2] != o) {
					continue
				}

				if len(a.Lhs) == len(a.Rhs) {
					result = append(result, a.Rhs[i])

					continue
				}

				if v := producer(a, i); v != nil {
					result = append(result, v)
				} else {
					complete = false
				}
			}

			return true
		},
	)

	return result, complete
}

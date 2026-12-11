package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func checkFactories(
	p *packages.Package,
	results *output.Results,
	body *ast.BlockStmt,
	s *Summaries,
) {
	ast.Inspect(
		body,
		func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.AssignStmt:
				if len(v.Lhs) != len(v.Rhs) {
					return true
				}

				for i, l := range v.Lhs {
					if selector, okay := l.(*ast.SelectorExpr); okay {
						field, _ := p.TypesInfo.Uses[selector.Sel].(*types.Var)
						checkFactory(p, results, body, s, field, v.Rhs[i])
					}
				}
			case *ast.KeyValueExpr:
				if key, okay := v.Key.(*ast.Ident); okay {
					field, _ := p.TypesInfo.Uses[key].(*types.Var)
					checkFactory(p, results, body, s, field, v.Value)
				}
			}

			return true
		},
	)
}

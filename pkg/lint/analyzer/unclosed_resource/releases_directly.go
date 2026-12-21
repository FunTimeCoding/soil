package unclosed_resource

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func (s *Summaries) releasesDirectly(
	p *packages.Package,
	statement ast.Stmt,
	o *types.Var,
) bool {
	var result bool
	ast.Inspect(
		statement,
		func(n ast.Node) bool {
			if result {
				return false
			}

			switch n.(type) {
			case *ast.BlockStmt, *ast.FuncLit, *ast.CaseClause, *ast.CommClause:
				return false
			}

			result = s.releasesVariable(p, n, o)

			return !result
		},
	)

	return result
}

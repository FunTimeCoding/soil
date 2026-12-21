package unclosed_resource

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func closes(
	p *packages.Package,
	body *ast.BlockStmt,
	o *types.Var,
	s *Summaries,
) bool {
	var result bool
	ast.Inspect(
		body,
		func(n ast.Node) bool {
			if result {
				return false
			}

			result = s.releasesVariable(p, n, o)

			return !result
		},
	)

	return result
}

package unclosed_resource

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func (s *Summaries) releasedEarlier(
	p *packages.Package,
	body *ast.BlockStmt,
	r *ast.ReturnStmt,
	o *types.Var,
) bool {
	path := enclosingPath(body, r)

	for i := 0; i+1 < len(path); i++ {
		for _, statement := range statementList(path[i]) {
			if statement == path[i+1] {
				break
			}

			if s.releasesDirectly(p, statement, o) {
				return true
			}
		}
	}

	return false
}

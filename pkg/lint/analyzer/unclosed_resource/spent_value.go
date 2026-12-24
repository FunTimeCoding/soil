package unclosed_resource

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func spentValue(
	p *packages.Package,
	body *ast.BlockStmt,
	r *ast.ReturnStmt,
	e ast.Expr,
) bool {
	switch v := ast.Unparen(e).(type) {
	case *ast.Ident:
		o, okay := p.TypesInfo.Uses[v].(*types.Var)
		var s *Summaries

		return okay && assignedOnce(p, body, o) &&
			s.releasedEarlier(p, body, r, o)
	case *ast.CallExpr:
		return callee(p, v) != nil
	}

	return false
}

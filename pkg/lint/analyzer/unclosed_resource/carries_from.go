package unclosed_resource

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func (s *Summaries) carriesFrom(
	p *packages.Package,
	e ast.Expr,
	o *types.Var,
) bool {
	if rootIdentifier(p, e) != o {
		return false
	}

	return s.obligates(p.TypesInfo.TypeOf(e))
}

package unclosed_resource

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func (s *Summaries) releasesVariable(
	p *packages.Package,
	n ast.Node,
	o *types.Var,
) bool {
	switch v := n.(type) {
	case *ast.SelectorExpr:
		return s.isReleasing(p, v) && s.ownerRoot(p, v.X) == o
	case *ast.CallExpr:
		return s.disposesArgument(p, v, o)
	}

	return false
}

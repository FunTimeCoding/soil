package nil_assertion

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func same(
	p *packages.Package,
	a ast.Expr,
	b ast.Expr,
) bool {
	x, okay := a.(*ast.Ident)
	y, alsoOkay := b.(*ast.Ident)

	if okay || alsoOkay {
		if !okay || !alsoOkay {
			return false
		}

		o := p.TypesInfo.ObjectOf(x)

		return o != nil && o == p.TypesInfo.ObjectOf(y)
	}

	return types.ExprString(a) == types.ExprString(b)
}

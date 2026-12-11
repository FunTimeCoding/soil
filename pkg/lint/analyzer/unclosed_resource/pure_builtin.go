package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func pureBuiltin(
	p *packages.Package,
	c *ast.CallExpr,
) bool {
	i, okay := ast.Unparen(c.Fun).(*ast.Ident)

	if !okay {
		return false
	}

	b, okay := p.TypesInfo.Uses[i].(*types.Builtin)

	return okay && constant.PureBuiltins[b.Name()]
}

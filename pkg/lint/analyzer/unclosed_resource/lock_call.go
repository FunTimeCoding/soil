package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"strings"
)

func lockCall(
	p *packages.Package,
	c *ast.CallExpr,
	r *types.Var,
) bool {
	s, okay := c.Fun.(*ast.SelectorExpr)

	if !okay || !constant.LockMethods[s.Sel.Name] || r == nil ||
		rootIdentifier(p, s.X) != r {
		return false
	}

	t := p.TypesInfo.TypeOf(s.X)

	return t != nil && constant.LockTypes[strings.TrimPrefix(t.String(), "*")]
}

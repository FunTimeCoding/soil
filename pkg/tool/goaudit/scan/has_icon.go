package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"go/ast"
)

func hasIcon(layouts []*ast.CallExpr) bool {
	if len(layouts) == 0 || len(layouts[0].Args) < 3 {
		return false
	}

	i, okay := layouts[0].Args[2].(*ast.Ident)

	return !okay || i.Name != constant.NilIdentifier
}

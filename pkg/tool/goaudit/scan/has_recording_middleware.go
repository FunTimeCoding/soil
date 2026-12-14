package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"go/ast"
	"slices"
)

func hasRecordingMiddleware(
	a ast.Expr,
	names []string,
) bool {
	l, okay := a.(*ast.CompositeLit)

	if !okay {
		return false
	}

	for _, element := range l.Elts {
		c, okay := element.(*ast.CallExpr)

		if !okay || len(c.Args) == 0 {
			continue
		}

		f := c.Fun

		if i, okay := f.(*ast.IndexExpr); okay {
			f = i.X
		}

		m, okay := f.(*ast.SelectorExpr)

		if !okay || m.Sel.Name != constant.RecordingMiddlewareFunction {
			continue
		}

		if i, okay := c.Args[0].(*ast.Ident); okay &&
			slices.Contains(names, i.Name) {
			return true
		}
	}

	return false
}

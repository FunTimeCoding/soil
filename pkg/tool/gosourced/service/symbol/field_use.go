package symbol

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"go/ast"
	"go/token"
)

func fieldUse(
	stack []ast.Node,
	method string,
) string {
	read := stack[len(stack)-1]

	if len(stack) < 2 {
		return constant.FieldRead
	}

	switch parent := stack[len(stack)-2].(type) {
	case *ast.AssignStmt:
		for _, l := range parent.Lhs {
			if l == read {
				return constant.FieldWritten
			}
		}
	case *ast.IncDecStmt:
		return constant.FieldWritten
	case *ast.UnaryExpr:
		if parent.Op == token.AND {
			return constant.FieldAddressed
		}
	case *ast.SelectorExpr:
		if parent.X != read || parent.Sel.Name != method || len(stack) < 3 {
			break
		}

		if call, okay := stack[len(stack)-3].(*ast.CallExpr); okay &&
			call.Fun == parent {
			return constant.FieldChained
		}
	}

	return constant.FieldRead
}

package nil_assertion

import "go/ast"

func isNil(x ast.Expr) bool {
	i, okay := x.(*ast.Ident)

	return okay && i.Name == "nil"
}

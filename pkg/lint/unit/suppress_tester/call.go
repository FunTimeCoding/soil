package suppress_tester

import "go/ast"

func (o *Tester) Call(line int) *ast.CallExpr {
	o.t.Helper()

	return lineNode[*ast.CallExpr](o, line)
}

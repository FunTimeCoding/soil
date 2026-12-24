package suppress_tester

import "go/ast"

func (o *Tester) Literal(line int) *ast.CompositeLit {
	o.t.Helper()

	return lineNode[*ast.CompositeLit](o, line)
}

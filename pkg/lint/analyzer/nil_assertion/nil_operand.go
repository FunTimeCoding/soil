package nil_assertion

import (
	"go/ast"
	"go/token"
)

func nilOperand(x ast.Expr) (ast.Expr, token.Token) {
	b, okay := x.(*ast.BinaryExpr)

	if !okay || (b.Op != token.EQL && b.Op != token.NEQ) {
		return nil, token.ILLEGAL
	}

	if isNil(b.Y) {
		return b.X, b.Op
	}

	if isNil(b.X) {
		return b.Y, b.Op
	}

	return nil, token.ILLEGAL
}

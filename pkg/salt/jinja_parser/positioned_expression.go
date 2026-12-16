package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/token"
)

func positionedExpression(
	t *token.Token,
	kind constant.ExpressionKind,
	operands ...*expression.Expression,
) *expression.Expression {
	return expression.New(kind, t.Line, t.Column, operands...)
}

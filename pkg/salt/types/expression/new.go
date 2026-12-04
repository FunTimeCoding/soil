package expression

import "github.com/funtimecoding/soil/pkg/salt/constant"

func New(
	kind constant.ExpressionKind,
	line int,
	column int,
	operands ...*Expression,
) *Expression {
	return &Expression{
		Kind:     kind,
		Line:     line,
		Column:   column,
		Operands: operands,
	}
}

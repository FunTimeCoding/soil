package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func signOperation(
	kind constant.ExpressionKind,
	operand *value.Value,
) *value.Value {
	if b := blockingValue(operand); b != nil {
		return b
	}

	number, integer, isNumeric := numericValue(operand)

	switch {
	case !isNumeric:
		return value.NewKind(constant.ValueKindUnknown)
	case kind == constant.ExpressionKindNeg:
		return value.NewNumber(-number, integer)
	}

	return value.NewNumber(number, integer)
}

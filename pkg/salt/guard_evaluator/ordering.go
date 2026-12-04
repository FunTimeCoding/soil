package guard_evaluator

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func ordering(
	operator string,
	left *value.Value,
	right *value.Value,
) *value.Value {
	if b := blockingValue(left, right); b != nil {
		return b
	}

	leftNumber, _, leftNumeric := numericValue(left)
	rightNumber, _, rightNumeric := numericValue(right)
	var order int

	switch {
	case leftNumeric && rightNumeric:
		order = cmp.Compare(leftNumber, rightNumber)
	case left.Kind == constant.ValueKindString &&
		right.Kind == constant.ValueKindString:
		order = cmp.Compare(left.Text, right.Text)
	default:
		return value.NewKind(constant.ValueKindUnknown)
	}

	switch operator {
	case constant.CompareOperands["<"]:
		return value.NewBoolean(order < 0)
	case constant.CompareOperands["<="]:
		return value.NewBoolean(order <= 0)
	case constant.CompareOperands[">"]:
		return value.NewBoolean(order > 0)
	case constant.CompareOperands[">="]:
		return value.NewBoolean(order >= 0)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

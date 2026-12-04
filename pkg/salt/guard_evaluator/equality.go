package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func equality(
	left *value.Value,
	right *value.Value,
) *value.Value {
	if b := blockingValue(left, right); b != nil {
		return b
	}

	leftNumber, _, leftNumeric := numericValue(left)
	rightNumber, _, rightNumeric := numericValue(right)

	switch {
	case leftNumeric && rightNumeric:
		return value.NewBoolean(leftNumber == rightNumber)
	case left.Kind != right.Kind:
		return value.NewBoolean(false)
	case left.Kind == constant.ValueKindString:
		return value.NewBoolean(left.Text == right.Text)
	case left.Kind == constant.ValueKindNone:
		return value.NewBoolean(true)
	case left.Kind == constant.ValueKindList:
		if len(left.Items) != len(right.Items) {
			return value.NewBoolean(false)
		}

		return listEquality(left.Items, right.Items)
	case left.Partial || right.Partial:
		return value.NewKind(constant.ValueKindUnknown)
	}

	return dictionaryEquality(left, right)
}

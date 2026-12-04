package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"math"
	"slices"
)

func arithmeticOperation(
	kind constant.ExpressionKind,
	left *value.Value,
	right *value.Value,
) *value.Value {
	if b := blockingValue(left, right); b != nil {
		return b
	}

	if kind == constant.ExpressionKindAdd {
		switch {
		case left.Kind == constant.ValueKindString &&
			right.Kind == constant.ValueKindString:

			return value.NewString(join.Empty(left.Text, right.Text))
		case left.Kind == constant.ValueKindList &&
			right.Kind == constant.ValueKindList:

			return value.NewList(slices.Concat(left.Items, right.Items))
		}
	}

	a, aInteger, aNumeric := numericValue(left)
	b, bInteger, bNumeric := numericValue(right)
	integer := aInteger && bInteger

	if !aNumeric || !bNumeric {
		return value.NewKind(constant.ValueKindUnknown)
	}

	divides := kind == constant.ExpressionKindDiv ||
		kind == constant.ExpressionKindFloorDiv ||
		kind == constant.ExpressionKindMod

	if divides && b == 0 {
		return value.NewKind(constant.ValueKindUnknown)
	}

	switch kind {
	case constant.ExpressionKindAdd:
		return value.NewNumber(a+b, integer)
	case constant.ExpressionKindSub:
		return value.NewNumber(a-b, integer)
	case constant.ExpressionKindMul:
		return value.NewNumber(a*b, integer)
	case constant.ExpressionKindDiv:
		return value.NewNumber(a/b, false)
	case constant.ExpressionKindFloorDiv:
		return value.NewNumber(math.Floor(a/b), integer)
	case constant.ExpressionKindMod:
		return value.NewNumber(a-b*math.Floor(a/b), integer)
	case constant.ExpressionKindPow:
		return value.NewNumber(math.Pow(a, b), integer && b >= 0)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

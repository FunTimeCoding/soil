package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func comparison(
	operator string,
	left *value.Value,
	right *value.Value,
) *value.Value {
	switch operator {
	case constant.CompareOperands["=="]:
		return equality(left, right)
	case constant.CompareOperands["!="]:
		return negation(equality(left, right))
	case constant.OperandIn:
		return membership(left, right)
	case constant.OperandNotIn:
		return negation(membership(left, right))
	}

	return ordering(operator, left, right)
}

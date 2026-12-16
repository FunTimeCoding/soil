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
	case constant.OperandMembership:
		return membership(left, right)
	case constant.OperandNonMembership:
		return negation(membership(left, right))
	}

	return ordering(operator, left, right)
}

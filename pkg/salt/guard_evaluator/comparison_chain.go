package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) comparisonChain(x *expression.Expression) *value.Value {
	left := e.Value(x.Operands[0])
	result := value.NewBoolean(true)

	for _, o := range x.Operands[1:] {
		right := e.Value(o.Operands[0])
		step := comparison(o.Name, left, right)

		switch step.Truth() {
		case constant.TruthFalse:
			return step
		case constant.TruthFailed:
			if result.Kind == constant.ValueKindUnknown {
				return result
			}

			return value.NewKind(constant.ValueKindFailed)
		case constant.TruthUnknown:
			result = value.NewKind(constant.ValueKindUnknown)
		}

		left = right
	}

	return result
}

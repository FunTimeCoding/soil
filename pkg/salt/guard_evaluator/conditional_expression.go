package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) conditionalExpression(x *expression.Expression) *value.Value {
	switch e.Truth(x.Operands[0]) {
	case constant.TruthTrue:
		return e.Value(x.Operands[1])
	case constant.TruthFalse:
		if x.Operands[2] == nil {
			return value.NewKind(constant.ValueKindUndefined)
		}

		return e.Value(x.Operands[2])
	case constant.TruthFailed:
		return value.NewKind(constant.ValueKindFailed)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

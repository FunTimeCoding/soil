package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) logicalOperation(x *expression.Expression) *value.Value {
	left := e.Value(x.Operands[0])
	decides := constant.TruthFalse

	if x.Kind == constant.ExpressionKindOr {
		decides = constant.TruthTrue
	}

	switch truth := left.Truth(); truth {
	case constant.TruthFailed:
		return value.NewKind(constant.ValueKindFailed)
	case constant.TruthUnknown:
		return value.NewKind(constant.ValueKindUnknown)
	case decides:
		return left
	}

	return e.Value(x.Operands[1])
}

package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) functionCall(x *expression.Expression) *value.Value {
	callee := x.Operands[0]

	if x.Spread != nil || x.KeywordSpread != nil {
		return value.NewKind(constant.ValueKindUnknown)
	}

	switch callee.Kind {
	case constant.ExpressionKindGetattr:
		object := e.Value(callee.Operands[0])
		kind, known := constant.Methods[callee.Name]

		if b := blockingValue(object); b != nil || !known {
			return failureOrUnknown(b)
		}

		return methodCall(object, kind, e.positionalArguments(x))
	case constant.ExpressionKindGetitem:
		if salt, isSalt := e.saltFunction(callee); isSalt {
			return e.saltCall(salt, x)
		}
	}

	return value.NewKind(constant.ValueKindUnknown)
}

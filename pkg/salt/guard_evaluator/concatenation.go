package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strings"
)

func (e *Evaluator) concatenation(x *expression.Expression) *value.Value {
	var b strings.Builder
	var result *value.Value

	for _, o := range x.Operands {
		part := e.Value(o)

		if blocking := blockingValue(part); blocking != nil {
			if blocking.Kind == constant.ValueKindFailed {
				return blocking
			}

			result = blocking

			continue
		}

		text, printable := part.Printed()

		if !printable {
			result = value.NewKind(constant.ValueKindUnknown)
		}

		b.WriteString(text)
	}

	if result != nil {
		return result
	}

	return value.NewString(b.String())
}

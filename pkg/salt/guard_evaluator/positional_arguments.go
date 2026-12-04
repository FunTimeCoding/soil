package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) positionalArguments(x *expression.Expression) []*value.Value {
	var result []*value.Value

	for _, a := range x.Operands[1:] {
		result = append(result, e.Value(a))
	}

	return result
}

package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) keywordArgument(
	x *expression.Expression,
	name string,
	positional []*value.Value,
	position int,
) *value.Value {
	for _, k := range x.Keywords {
		if k.Name == name {
			return e.Value(k.Operands[0])
		}
	}

	if position < len(positional) {
		return positional[position]
	}

	return nil
}

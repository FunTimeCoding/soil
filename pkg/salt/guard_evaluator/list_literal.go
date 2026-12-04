package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) listLiteral(x *expression.Expression) *value.Value {
	var items []*value.Value

	for _, o := range x.Operands {
		item := e.Value(o)

		if item.Kind == constant.ValueKindFailed {
			return item
		}

		items = append(items, item)
	}

	return value.NewList(items)
}

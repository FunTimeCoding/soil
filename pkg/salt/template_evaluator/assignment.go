package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) assignment(
	n *node.Node,
	reach constant.Truth,
) {
	v := e.expressions.Value(n.Expression)
	e.valueFailure(v, reach)
	e.mutation(n.Expression)

	if n.Target.Kind == constant.ExpressionKindName {
		e.expressions.Assign(n.Target.Name, v)

		return
	}

	for _, target := range n.Target.Operands {
		if target.Kind == constant.ExpressionKindName {
			e.expressions.Assign(
				target.Name,
				value.NewKind(constant.ValueKindUnknown),
			)
		}
	}
}

package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) loopBody(
	n *node.Node,
	reach constant.Truth,
) {
	iterable := e.expressions.Value(n.Expression)
	e.mutation(n.Expression)
	filled := iterableTruth(iterable)

	if filled == constant.TruthFailed {
		e.failure(reach)
	}

	if filled == constant.TruthTrue && n.Condition != nil {
		filled = constant.TruthUnknown
	}

	e.result.Loops[n.Expression] = filled
	start := e.expressions.Snapshot()
	targets := n.Target.Operands

	if n.Target.Kind == constant.ExpressionKindName {
		targets = []*expression.Expression{n.Target}
	}

	for _, target := range targets {
		e.expressions.Assign(
			target.Name,
			value.NewKind(constant.ValueKindUnknown),
		)
	}

	e.walk(n.Body, evaluation.Conjunction(reach, filled))
	e.expressions.Restore(start)

	for name := range e.mutated {
		if _, outer := start[name]; outer {
			e.expressions.Assign(name, value.NewKind(constant.ValueKindUnknown))
		}
	}

	if empty := evaluation.Negation(filled); empty != constant.TruthFalse {
		e.walk(n.Otherwise, evaluation.Conjunction(reach, empty))
	}
}

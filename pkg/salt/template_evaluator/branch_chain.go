package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/template_evaluator/branch_outcome"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (e *Evaluator) branchChain(
	n *node.Node,
	reach constant.Truth,
) {
	start := e.expressions.Snapshot()
	var outcomes []*branch_outcome.Outcome
	pending := constant.TruthTrue

	for _, b := range append([]*node.Node{n}, n.Alternatives...) {
		if pending == constant.TruthFalse {
			break
		}

		t := e.expressions.Truth(b.Condition)
		e.result.Conditions[b.Condition] = t
		e.mutation(b.Condition)

		if t == constant.TruthFailed {
			e.failure(evaluation.Conjunction(reach, pending))
		}

		taken := evaluation.Conjunction(pending, t)
		outcomes = append(outcomes, e.branchBody(b.Body, reach, taken, start))
		pending = evaluation.Conjunction(pending, evaluation.Negation(t))
	}

	if pending != constant.TruthFalse {
		outcomes = append(
			outcomes,
			e.branchBody(n.Otherwise, reach, pending, start),
		)
	}

	e.expressions.Restore(mergedVariables(start, outcomes))
}

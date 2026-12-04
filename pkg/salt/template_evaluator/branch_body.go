package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/template_evaluator/branch_outcome"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) branchBody(
	body []*node.Node,
	reach constant.Truth,
	taken constant.Truth,
	start map[string]*value.Value,
) *branch_outcome.Outcome {
	e.expressions.Restore(start)

	if taken != constant.TruthFalse {
		e.walk(body, evaluation.Conjunction(reach, taken))
	}

	return branch_outcome.New(taken, e.expressions.Snapshot())
}

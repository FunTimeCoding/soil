package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (e *Evaluator) Evaluate(template *node.Node) *evaluation.Evaluation {
	e.walk(template.Body, constant.TruthTrue)

	return e.result
}

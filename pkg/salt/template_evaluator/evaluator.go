package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/guard_evaluator"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
)

type Evaluator struct {
	expressions *guard_evaluator.Evaluator
	result      *evaluation.Evaluation
	mutated     map[string]bool
}

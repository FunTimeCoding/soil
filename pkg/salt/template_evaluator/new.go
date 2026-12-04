package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/guard_evaluator"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
)

func New(m *minion.Minion) *Evaluator {
	return &Evaluator{
		expressions: guard_evaluator.New(m),
		result:      evaluation.New(),
		mutated:     map[string]bool{},
	}
}

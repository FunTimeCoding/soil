package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"maps"
)

func (e *Evaluator) Restore(variables map[string]*value.Value) {
	e.variables = maps.Clone(variables)
}

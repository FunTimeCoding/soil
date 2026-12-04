package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"maps"
)

func (e *Evaluator) Snapshot() map[string]*value.Value {
	return maps.Clone(e.variables)
}

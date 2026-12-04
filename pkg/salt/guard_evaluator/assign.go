package guard_evaluator

import "github.com/funtimecoding/soil/pkg/salt/types/value"

func (e *Evaluator) Assign(
	name string,
	v *value.Value,
) {
	e.variables[name] = v
}

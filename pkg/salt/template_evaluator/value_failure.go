package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) valueFailure(
	v *value.Value,
	reach constant.Truth,
) {
	if v.Kind == constant.ValueKindFailed {
		e.failure(reach)
	}
}

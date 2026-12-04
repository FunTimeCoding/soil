package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func chainFailure(
	sofar *value.Value,
	failed *value.Value,
) *value.Value {
	if sofar.Kind == constant.ValueKindUnknown {
		return sofar
	}

	return failed
}

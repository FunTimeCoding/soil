package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func negation(v *value.Value) *value.Value {
	switch v.Truth() {
	case constant.TruthTrue:
		return value.NewBoolean(false)
	case constant.TruthFalse:
		return value.NewBoolean(true)
	case constant.TruthFailed:
		return value.NewKind(constant.ValueKindFailed)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

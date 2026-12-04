package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func defaultFilter(
	subject *value.Value,
	fallback *value.Value,
	boolean *value.Value,
) *value.Value {
	if fallback == nil {
		fallback = value.NewString("")
	}

	if subject.Kind == constant.ValueKindUndefined {
		return fallback
	}

	if boolean == nil || boolean.Truth() == constant.TruthFalse {
		return subject
	}

	switch boolean.Truth() {
	case constant.TruthFailed:
		return value.NewKind(constant.ValueKindFailed)
	case constant.TruthUnknown:
		return value.NewKind(constant.ValueKindUnknown)
	}

	switch subject.Truth() {
	case constant.TruthFalse:
		return fallback
	case constant.TruthUnknown:
		return value.NewKind(constant.ValueKindUnknown)
	}

	return subject
}

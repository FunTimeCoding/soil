package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func blockingValue(values ...*value.Value) *value.Value {
	var result *value.Value

	for _, v := range values {
		switch v.Kind {
		case constant.ValueKindFailed, constant.ValueKindUndefined:
			return value.NewKind(constant.ValueKindFailed)
		case constant.ValueKindUnknown:
			result = v
		}
	}

	return result
}

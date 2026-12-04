package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func failureOrUnknown(b *value.Value) *value.Value {
	if b != nil && b.Kind == constant.ValueKindFailed {
		return b
	}

	return value.NewKind(constant.ValueKindUnknown)
}

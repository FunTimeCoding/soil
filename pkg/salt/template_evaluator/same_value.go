package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func sameValue(
	left *value.Value,
	right *value.Value,
) bool {
	switch {
	case left == right:
		return true
	case left == nil || right == nil:
		return false
	case left.Kind == constant.ValueKindUnknown || left.Kind == constant.ValueKindFailed:
		return false
	case left.Partial || right.Partial:
		return false
	}

	return left.String() == right.String()
}

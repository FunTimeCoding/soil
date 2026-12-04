package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func listMembership(
	needle *value.Value,
	items []*value.Value,
) *value.Value {
	result := value.NewBoolean(false)

	for _, item := range items {
		switch step := equality(item, needle); step.Truth() {
		case constant.TruthTrue:
			if result.Kind == constant.ValueKindUnknown {
				return result
			}

			return step
		case constant.TruthFailed:
			return chainFailure(result, step)
		case constant.TruthUnknown:
			result = step
		}
	}

	return result
}

package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func listEquality(
	left []*value.Value,
	right []*value.Value,
) *value.Value {
	result := value.NewBoolean(true)

	for i := range left {
		switch step := equality(left[i], right[i]); step.Truth() {
		case constant.TruthFalse:
			return step
		case constant.TruthFailed:
			return chainFailure(result, step)
		case constant.TruthUnknown:
			result = step
		}
	}

	return result
}

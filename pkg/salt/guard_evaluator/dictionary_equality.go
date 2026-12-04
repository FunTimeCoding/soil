package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"maps"
	"slices"
)

func dictionaryEquality(
	left *value.Value,
	right *value.Value,
) *value.Value {
	keys := slices.Sorted(maps.Keys(left.Entries))

	if !slices.Equal(keys, slices.Sorted(maps.Keys(right.Entries))) {
		return value.NewBoolean(false)
	}

	result := value.NewBoolean(true)

	for _, key := range keys {
		switch step := equality(left.Entries[key], right.Entries[key]); step.Truth() {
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

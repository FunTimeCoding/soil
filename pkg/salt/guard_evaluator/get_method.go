package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func getMethod(
	dictionary *value.Value,
	arguments []*value.Value,
) *value.Value {
	if len(arguments) == 0 || len(arguments) > 2 {
		return value.NewKind(constant.ValueKindUnknown)
	}

	key := arguments[0]

	if b := blockingValue(key); b != nil {
		return b
	}

	if key.Kind != constant.ValueKindString {
		return value.NewKind(constant.ValueKindUnknown)
	}

	result := dictionary.Lookup(key.Text)

	if result.Kind != constant.ValueKindUndefined {
		return result
	}

	if len(arguments) == 2 {
		return arguments[1]
	}

	return value.NewKind(constant.ValueKindNone)
}

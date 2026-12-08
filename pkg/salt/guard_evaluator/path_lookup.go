package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strings"
)

func pathLookup(
	root *value.Value,
	key string,
	delimiter string,
	fallback *value.Value,
) *value.Value {
	current := root

	for part := range strings.SplitSeq(key, delimiter) {
		switch current.Kind {
		case constant.ValueKindDictionary:
			current = current.Lookup(part)
		case constant.ValueKindList:
			current = listElement(current, part)
		default:
			return value.NewKind(constant.ValueKindUnknown)
		}

		switch current.Kind {
		case constant.ValueKindUnknown:
			return current
		case constant.ValueKindUndefined:
			return fallback
		}
	}

	return current
}

package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func indexLookup(
	object *value.Value,
	index int,
) *value.Value {
	var length int

	switch object.Kind {
	case constant.ValueKindList:
		length = len(object.Items)
	case constant.ValueKindString:
		length = len([]rune(object.Text))
	default:
		return value.NewKind(constant.ValueKindUndefined)
	}

	if index < 0 {
		index += length
	}

	if index < 0 || index >= length {
		return value.NewKind(constant.ValueKindUndefined)
	}

	if object.Kind == constant.ValueKindString {
		return value.NewString(string([]rune(object.Text)[index]))
	}

	return object.Items[index]
}

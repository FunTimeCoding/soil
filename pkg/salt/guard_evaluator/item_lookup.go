package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func itemLookup(
	object *value.Value,
	key *value.Value,
) *value.Value {
	if b := blockingValue(object, key); b != nil {
		return b
	}

	switch {
	case object.Kind == constant.ValueKindDictionary &&
		key.Kind == constant.ValueKindString:

		return object.Lookup(key.Text)
	case object.Kind == constant.ValueKindDictionary:
		if object.Partial {
			return value.NewKind(constant.ValueKindUnknown)
		}
	case key.Kind == constant.ValueKindNumber && key.Integer:
		return indexLookup(object, int(key.Number))
	}

	return value.NewKind(constant.ValueKindUndefined)
}

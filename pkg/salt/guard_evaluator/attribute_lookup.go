package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"slices"
)

func attributeLookup(
	object *value.Value,
	name string,
) *value.Value {
	if b := blockingValue(object); b != nil {
		return b
	}

	if object.Kind == constant.ValueKindDictionary &&
		!slices.Contains(constant.DictionaryMethods, name) {
		return object.Lookup(name)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

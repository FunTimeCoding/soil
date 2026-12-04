package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strings"
)

func methodCall(
	object *value.Value,
	kind constant.BuiltinKind,
	arguments []*value.Value,
) *value.Value {
	if kind == constant.BuiltinGet && object.Kind == constant.ValueKindDictionary {
		return getMethod(object, arguments)
	}

	if object.Kind != constant.ValueKindString {
		return value.NewKind(constant.ValueKindUnknown)
	}

	switch kind {
	case constant.BuiltinStartsWith, constant.BuiltinEndsWith:
		if len(arguments) != 1 {
			return value.NewKind(constant.ValueKindUnknown)
		}

		return affixMethod(object.Text, arguments[0], kind)
	case constant.BuiltinLower:
		return value.NewString(strings.ToLower(object.Text))
	case constant.BuiltinUpper:
		return value.NewString(strings.ToUpper(object.Text))
	case constant.BuiltinStrip:
		if len(arguments) == 0 {
			return value.NewString(strings.TrimSpace(object.Text))
		}
	}

	return value.NewKind(constant.ValueKindUnknown)
}

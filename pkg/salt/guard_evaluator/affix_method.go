package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strings"
)

func affixMethod(
	text string,
	affix *value.Value,
	kind constant.BuiltinKind,
) *value.Value {
	if b := blockingValue(affix); b != nil {
		return b
	}

	var affixes []string

	switch affix.Kind {
	case constant.ValueKindString:
		affixes = []string{affix.Text}
	case constant.ValueKindList:
		for _, a := range affix.Items {
			if a.Kind != constant.ValueKindString {
				return value.NewKind(constant.ValueKindUnknown)
			}

			affixes = append(affixes, a.Text)
		}
	default:
		return value.NewKind(constant.ValueKindUnknown)
	}

	for _, a := range affixes {
		if kind == constant.BuiltinStartsWith && strings.HasPrefix(text, a) ||
			kind == constant.BuiltinEndsWith && strings.HasSuffix(text, a) {
			return value.NewBoolean(true)
		}
	}

	return value.NewBoolean(false)
}

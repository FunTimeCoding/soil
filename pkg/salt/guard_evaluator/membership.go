package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strings"
)

func membership(
	needle *value.Value,
	haystack *value.Value,
) *value.Value {
	if b := blockingValue(haystack); b != nil {
		return b
	}

	if haystack.Kind == constant.ValueKindList {
		return listMembership(needle, haystack.Items)
	}

	if b := blockingValue(needle); b != nil {
		return b
	}

	switch {
	case haystack.Kind == constant.ValueKindString &&
		needle.Kind == constant.ValueKindString:

		return value.NewBoolean(strings.Contains(haystack.Text, needle.Text))
	case haystack.Kind == constant.ValueKindDictionary &&
		needle.Kind == constant.ValueKindString:

		if found := haystack.Lookup(needle.Text); found.Kind == constant.ValueKindUnknown {
			return found
		}

		_, present := haystack.Entries[needle.Text]

		return value.NewBoolean(present)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

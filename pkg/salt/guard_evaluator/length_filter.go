package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func lengthFilter(subject *value.Value) *value.Value {
	switch {
	case subject.Kind == constant.ValueKindString:
		return value.NewNumber(float64(len([]rune(subject.Text))), true)
	case subject.Kind == constant.ValueKindList:
		return value.NewNumber(float64(len(subject.Items)), true)
	case subject.Kind == constant.ValueKindDictionary && !subject.Partial:
		return value.NewNumber(float64(len(subject.Entries)), true)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

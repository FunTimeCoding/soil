package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"regexp"
)

func patternMatch(
	subject *value.Value,
	pattern *value.Value,
) *value.Value {
	if b := blockingValue(subject, pattern); b != nil {
		return b
	}

	if subject.Kind != constant.ValueKindString ||
		pattern.Kind != constant.ValueKindString {
		return value.NewKind(constant.ValueKindUnknown)
	}

	expression, e := regexp.Compile(
		join.Empty("^(?:", pattern.Text, constant.ParenClose),
	)

	if e != nil {
		return value.NewKind(constant.ValueKindUnknown)
	}

	return value.NewBoolean(expression.MatchString(subject.Text))
}

package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strconv"
	"strings"
)

func floatFilter(
	subject *value.Value,
	fallback *value.Value,
) *value.Value {
	if fallback == nil {
		fallback = value.NewNumber(0, false)
	}

	if number, _, isNumber := numericValue(subject); isNumber {
		return value.NewNumber(number, false)
	}

	if subject.Kind != constant.ValueKindString {
		return fallback
	}

	number, e := strconv.ParseFloat(strings.TrimSpace(subject.Text), 64)

	if e != nil {
		return fallback
	}

	return value.NewNumber(number, false)
}

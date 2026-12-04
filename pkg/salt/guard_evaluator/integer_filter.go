package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"math"
	"strconv"
	"strings"
)

func integerFilter(
	subject *value.Value,
	fallback *value.Value,
) *value.Value {
	if fallback == nil {
		fallback = value.NewNumber(0, true)
	}

	if number, _, isNumber := numericValue(subject); isNumber {
		return value.NewNumber(math.Trunc(number), true)
	}

	if subject.Kind != constant.ValueKindString {
		return fallback
	}

	text := strings.TrimSpace(subject.Text)

	if whole, e := strconv.ParseInt(text, 10, 64); e == nil {
		return value.NewNumber(float64(whole), true)
	}

	if number, e := strconv.ParseFloat(text, 64); e == nil &&
		!math.IsInf(number, 0) && !math.IsNaN(number) {
		return value.NewNumber(math.Trunc(number), true)
	}

	return fallback
}

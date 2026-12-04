package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strings"
)

func (e *Evaluator) filterCall(x *expression.Expression) *value.Value {
	subject := e.Value(x.Operands[0])
	kind, known := constant.Filters[x.Name]
	positional := e.positionalArguments(x)

	if known && kind == constant.BuiltinDefault {
		return defaultFilter(
			subject,
			e.keywordArgument(x, constant.FilterArguments[0], positional, 0),
			e.keywordArgument(x, constant.FilterArguments[1], positional, 1),
		)
	}

	if b := blockingValue(subject); b != nil || !known {
		return failureOrUnknown(b)
	}

	switch kind {
	case constant.BuiltinFloat:
		return floatFilter(
			subject,
			e.keywordArgument(x, constant.FilterArguments[2], positional, 0),
		)
	case constant.BuiltinInteger:
		if e.keywordArgument(x, constant.FilterArguments[3], positional, 1) != nil {
			return value.NewKind(constant.ValueKindUnknown)
		}

		return integerFilter(
			subject,
			e.keywordArgument(x, constant.FilterArguments[2], positional, 0),
		)
	case constant.BuiltinLength:
		return lengthFilter(subject)
	case constant.BuiltinLower, constant.BuiltinUpper, constant.BuiltinString:
		text, printable := subject.Printed()

		switch {
		case !printable:
			return value.NewKind(constant.ValueKindUnknown)
		case kind == constant.BuiltinLower:
			return value.NewString(strings.ToLower(text))
		case kind == constant.BuiltinUpper:
			return value.NewString(strings.ToUpper(text))
		}

		return value.NewString(text)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

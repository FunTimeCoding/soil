package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) testCall(x *expression.Expression) *value.Value {
	subject := e.Value(x.Operands[0])
	kind, known := constant.Tests[x.Name]

	switch subject.Kind {
	case constant.ValueKindFailed:
		return subject
	case constant.ValueKindUnknown:
		return value.NewKind(constant.ValueKindUnknown)
	}

	undefined := subject.Kind == constant.ValueKindUndefined

	switch {
	case !known:
		return value.NewKind(constant.ValueKindUnknown)
	case kind == constant.BuiltinDefined:
		return value.NewBoolean(!undefined)
	case kind == constant.BuiltinUndefined:
		return value.NewBoolean(undefined)
	case kind == constant.BuiltinNone:
		return value.NewBoolean(subject.Kind == constant.ValueKindNone)
	}

	positional := e.positionalArguments(x)

	for i, name := range constant.TestArguments {
		if e.keywordArgument(x, name, positional, i+1) != nil {
			return value.NewKind(constant.ValueKindUnknown)
		}
	}

	if len(positional) != 1 {
		return value.NewKind(constant.ValueKindUnknown)
	}

	return patternMatch(subject, positional[0])
}

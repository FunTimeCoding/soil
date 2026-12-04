package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) saltCall(
	kind constant.BuiltinKind,
	x *expression.Expression,
) *value.Value {
	positional := e.positionalArguments(x)
	key := e.keywordArgument(x, constant.SaltArguments[0], positional, 0)
	fallback := e.keywordArgument(x, constant.SaltArguments[1], positional, 1)
	delimiter := e.keywordArgument(x, constant.SaltArguments[2], positional, 2)

	if fallback == nil {
		fallback = value.NewString("")
	}

	if delimiter == nil {
		delimiter = value.NewString(constant.GrainDelimiter)
	}

	if key == nil {
		return value.NewKind(constant.ValueKindUnknown)
	}

	if b := blockingValue(key, delimiter); b != nil {
		return b
	}

	if key.Kind != constant.ValueKindString ||
		delimiter.Kind != constant.ValueKindString {
		return value.NewKind(constant.ValueKindUnknown)
	}

	switch kind {
	case constant.BuiltinGrainsGet:
		return pathLookup(e.grains, key.Text, delimiter.Text, fallback)
	case constant.BuiltinPillarGet:
		return pathLookup(e.pillar, key.Text, delimiter.Text, fallback)
	}

	return value.NewKind(constant.ValueKindUnknown)
}

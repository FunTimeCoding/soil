package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (e *Evaluator) saltFunction(
	callee *expression.Expression,
) (constant.BuiltinKind, bool) {
	object, key := callee.Operands[0], callee.Operands[1]

	if object.Kind != constant.ExpressionKindName ||
		key.Kind != constant.ExpressionKindConstant ||
		key.Literal != constant.LiteralKindString {
		return 0, false
	}

	if _, shadowed := e.variables[object.Name]; shadowed {
		return 0, false
	}

	if kind, found := constant.ContextNames[object.Name]; !found ||
		kind != constant.BuiltinSalt {
		return 0, false
	}

	kind, found := constant.SaltFunctions[key.Value]

	if !found {
		return constant.BuiltinSalt, true
	}

	return kind, true
}

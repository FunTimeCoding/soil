package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) Value(x *expression.Expression) *value.Value {
	switch x.Kind {
	case constant.ExpressionKindConstant:
		return constantLiteral(x)
	case constant.ExpressionKindName:
		return e.nameLookup(x.Name)
	case constant.ExpressionKindGetitem:
		return itemLookup(e.Value(x.Operands[0]), e.Value(x.Operands[1]))
	case constant.ExpressionKindGetattr:
		return attributeLookup(e.Value(x.Operands[0]), x.Name)
	case constant.ExpressionKindCall:
		return e.functionCall(x)
	case constant.ExpressionKindFilter:
		return e.filterCall(x)
	case constant.ExpressionKindTest:
		return e.testCall(x)
	case constant.ExpressionKindCompare:
		return e.comparisonChain(x)
	case constant.ExpressionKindAnd, constant.ExpressionKindOr:
		return e.logicalOperation(x)
	case constant.ExpressionKindNot:
		return negation(e.Value(x.Operands[0]))
	case constant.ExpressionKindCondExpr:
		return e.conditionalExpression(x)
	case constant.ExpressionKindList, constant.ExpressionKindTuple:
		return e.listLiteral(x)
	case constant.ExpressionKindDict:
		return e.dictionaryLiteral(x)
	case constant.ExpressionKindConcatenate:
		return e.concatenation(x)
	case constant.ExpressionKindAdd,
		constant.ExpressionKindSub,
		constant.ExpressionKindMul,
		constant.ExpressionKindDiv,
		constant.ExpressionKindFloorDiv,
		constant.ExpressionKindMod,
		constant.ExpressionKindPow:

		return arithmeticOperation(
			x.Kind,
			e.Value(x.Operands[0]),
			e.Value(x.Operands[1]),
		)
	case constant.ExpressionKindNeg, constant.ExpressionKindPositive:
		return signOperation(x.Kind, e.Value(x.Operands[0]))
	}

	return value.NewKind(constant.ValueKindUnknown)
}

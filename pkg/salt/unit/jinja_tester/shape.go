package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"strings"
)

func shape(e *expression.Expression) string {
	if e == nil {
		return ""
	}

	o := shapes(e.Operands)

	switch e.Kind {
	case constant.ExpressionKindName:
		return e.Name
	case constant.ExpressionKindConstant:
		return literalShape(e)
	case constant.ExpressionKindGetattr:
		return fmt.Sprintf("%s.%s", o[0], e.Name)
	case constant.ExpressionKindGetitem:
		return fmt.Sprintf("%s[%s]", o[0], o[1])
	case constant.ExpressionKindSlice:
		return fmt.Sprintf("%s:%s:%s", o[0], o[1], o[2])
	case constant.ExpressionKindCall:
		return fmt.Sprintf("%s(%s)", o[0], argumentList(e))
	case constant.ExpressionKindFilter:
		return fmt.Sprintf("(%s | %s%s)", o[0], e.Name, argumentShape(e))
	case constant.ExpressionKindTest:
		return fmt.Sprintf("(%s is %s%s)", o[0], e.Name, argumentShape(e))
	case constant.ExpressionKindCompare:
		return fmt.Sprintf("(%s)", strings.Join(o, " "))
	case constant.ExpressionKindOperand:
		return fmt.Sprintf("%s %s", e.Name, o[0])
	case constant.ExpressionKindNot:
		return fmt.Sprintf("not(%s)", o[0])
	case constant.ExpressionKindNeg:
		return fmt.Sprintf("-(%s)", o[0])
	case constant.ExpressionKindPositive:
		return fmt.Sprintf("+(%s)", o[0])
	case constant.ExpressionKindList:
		return fmt.Sprintf("[%s]", strings.Join(o, ", "))
	case constant.ExpressionKindTuple:
		return fmt.Sprintf("(%s,)", strings.Join(o, ", "))
	case constant.ExpressionKindDict:
		return fmt.Sprintf("{%s}", strings.Join(o, ", "))
	case constant.ExpressionKindPair:
		return fmt.Sprintf("%s: %s", o[0], o[1])
	case constant.ExpressionKindKeyword:
		return fmt.Sprintf("%s=%s", e.Name, o[0])
	case constant.ExpressionKindCondExpr:
		return fmt.Sprintf("(%s if %s else %s)", o[1], o[0], o[2])
	}

	return fmt.Sprintf(
		"(%s)",
		strings.Join(o, fmt.Sprintf(" %s ", constant.InfixOperators[e.Kind])),
	)
}

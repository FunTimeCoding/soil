package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func stringConstants(e *expression.Expression) []string {
	if e == nil {
		return nil
	}

	if e.Kind == constant.ExpressionKindConstant &&
		e.Literal == constant.LiteralKindString {
		return []string{e.Value}
	}

	var result []string
	children := append([]*expression.Expression{}, e.Operands...)
	children = append(children, e.Keywords...)
	children = append(children, e.Spread, e.KeywordSpread)

	for _, c := range children {
		result = append(result, stringConstants(c)...)
	}

	return result
}

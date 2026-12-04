package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"strings"
)

func pattern(e *expression.Expression) string {
	switch {
	case e == nil:
		return constant.PrintPlaceholder
	case e.Kind == constant.ExpressionKindConstant &&
		e.Literal == constant.LiteralKindString:

		return e.Value
	case e.Kind == constant.ExpressionKindConcatenate,
		e.Kind == constant.ExpressionKindAdd:
		var b strings.Builder

		for _, o := range e.Operands {
			b.WriteString(pattern(o))
		}

		return b.String()
	}

	return constant.PrintPlaceholder
}

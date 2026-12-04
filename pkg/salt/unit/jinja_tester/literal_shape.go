package jinja_tester

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func literalShape(e *expression.Expression) string {
	switch e.Literal {
	case constant.LiteralKindString:
		return join.Empty("'", e.Value, "'")
	case constant.LiteralKindNone:
		return constant.NoneLower
	}

	return e.Value
}

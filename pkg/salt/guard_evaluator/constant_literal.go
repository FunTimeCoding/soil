package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"strconv"
)

func constantLiteral(x *expression.Expression) *value.Value {
	switch x.Literal {
	case constant.LiteralKindString:
		return value.NewString(x.Value)
	case constant.LiteralKindBoolean:
		return value.NewBoolean(x.Value == constant.TrueLower)
	case constant.LiteralKindNone:
		return value.NewKind(constant.ValueKindNone)
	}

	number, e := strconv.ParseFloat(x.Value, 64)

	if e != nil {
		return value.NewKind(constant.ValueKindUnknown)
	}

	return value.NewNumber(number, x.Literal == constant.LiteralKindInteger)
}

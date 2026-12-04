package expression

import "github.com/funtimecoding/soil/pkg/salt/constant"

type Expression struct {
	Kind          constant.ExpressionKind
	Name          string
	Value         string
	Literal       constant.LiteralKind
	Operands      []*Expression
	Keywords      []*Expression
	Spread        *Expression
	KeywordSpread *Expression
	Line          int
	Column        int
}

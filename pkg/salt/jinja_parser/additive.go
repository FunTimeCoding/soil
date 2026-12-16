package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) additive() *expression.Expression {
	start := p.current()
	result := p.concatenate()

	for {
		t := p.current()

		if t == nil || t.Kind != constant.TokenKindOperator {
			return result
		}

		kind, found := constant.AdditiveKinds[t.Text]

		if !found {
			return result
		}

		p.next()
		result = positionedExpression(start, kind, result, p.concatenate())
	}
}

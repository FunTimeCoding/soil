package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) test(node *expression.Expression) *expression.Expression {
	start := p.next()
	negated := p.isName(constant.KeywordNegation)

	if negated {
		p.next()
	}

	result := positionedExpression(start, constant.ExpressionKindTest, node)
	result.Name = p.dottedName()

	switch {
	case p.isOperator(constant.ParenOpen):
		p.callArguments(result)
	case p.testArgumentFollows():
		if p.isName(constant.KeywordTest) {
			p.fail("tests cannot be chained with is")
		}

		result.Operands = append(result.Operands, p.postfix(p.primary()))
	}

	if negated {
		return positionedExpression(start, constant.ExpressionKindNot, result)
	}

	return result
}

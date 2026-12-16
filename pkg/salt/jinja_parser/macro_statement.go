package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) macroStatement() *node.Node {
	result := positionedNode(
		p.expect(constant.TokenKindName, constant.TagMacro),
		constant.NodeKindMacro,
	)
	result.Name = p.expect(constant.TokenKindName, "").Text
	p.expect(constant.TokenKindOperator, constant.ParenOpen)

	for !p.isOperator(constant.ParenClose) {
		if len(result.Arguments) > 0 {
			p.expect(constant.TokenKindOperator, constant.CommaSign)
		}

		argument := p.name()

		if argument.Kind != constant.ExpressionKindName {
			p.fail("argument name expected")
		}

		if p.isOperator(constant.AssignSign) {
			p.next()
			result.Defaults = append(result.Defaults, p.conditional())
		} else if len(result.Defaults) > 0 {
			p.fail("argument without default follows default")
		}

		result.Arguments = append(result.Arguments, argument)
	}

	p.expect(constant.TokenKindOperator, constant.ParenClose)
	result.Body = p.statements(true, constant.TagMacroEnd)

	return result
}

package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) forStatement() *node.Node {
	result := nodeAt(
		p.expect(constant.TokenKindName, constant.TagFor),
		constant.NodeKindFor,
	)
	result.Target = p.assignTarget(constant.KeywordIn)
	p.expect(constant.TokenKindName, constant.KeywordIn)
	result.Expression = p.tuple(false, p.or, constant.KeywordRecursive)

	if p.isName(constant.KeywordIf) {
		p.next()
		result.Condition = p.expression(true)
	}

	if p.isName(constant.KeywordRecursive) {
		p.fail("recursive loops not supported")
	}

	result.Body = p.statements(false, constant.TagEndFor, constant.TagElse)

	if p.next().Text == constant.TagElse {
		result.Otherwise = p.statements(true, constant.TagEndFor)
	}

	return result
}

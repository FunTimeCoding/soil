package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) loopStatement() *node.Node {
	result := positionedNode(
		p.expect(constant.TokenKindName, constant.TagLoop),
		constant.NodeKindLoop,
	)
	result.Target = p.assignTarget(constant.KeywordMembership)
	p.expect(constant.TokenKindName, constant.KeywordMembership)
	result.Expression = p.tuple(false, p.or, constant.KeywordRecursive)

	if p.isName(constant.KeywordConditional) {
		p.next()
		result.Condition = p.conditional()
	}

	if p.isName(constant.KeywordRecursive) {
		p.fail("recursive loops not supported")
	}

	result.Body = p.statements(
		false,
		constant.TagLoopEnd,
		constant.TagAlternative,
	)

	if p.next().Text == constant.TagAlternative {
		result.Otherwise = p.statements(true, constant.TagLoopEnd)
	}

	return result
}

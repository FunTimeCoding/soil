package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) includeStatement() *node.Node {
	result := positionedNode(
		p.expect(constant.TokenKindName, constant.TagInclude),
		constant.NodeKindInclude,
	)
	result.Expression = p.conditional()

	if p.isName(constant.KeywordIgnore) &&
		p.isAhead(1, constant.TokenKindName, constant.KeywordMissing) {
		p.next()
		p.next()
		result.IgnoreMissing = true
	}

	result.Context = p.importContext(true)

	return result
}

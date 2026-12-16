package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) importStatement() *node.Node {
	result := positionedNode(p.next(), constant.NodeKindImport)
	result.Expression = p.conditional()
	p.expect(constant.TokenKindName, constant.KeywordAlias)
	result.Name = p.expect(constant.TokenKindName, "").Text
	result.Context = p.importContext(false)

	return result
}

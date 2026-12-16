package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"strings"
)

func (p *Parser) selectiveImportStatement() *node.Node {
	result := positionedNode(
		p.expect(constant.TokenKindName, constant.TagSelectiveImport),
		constant.NodeKindSelectiveImport,
	)
	result.Expression = p.conditional()
	p.expect(constant.TokenKindName, constant.TagImport)

	for {
		if len(result.Names) > 0 {
			p.expect(constant.TokenKindOperator, constant.CommaSign)
		}

		if p.contextFollows() {
			result.Context = p.importContext(false)

			return result
		}

		name := p.expect(constant.TokenKindName, "").Text

		if strings.HasPrefix(name, string(constant.Underscore)) {
			p.fail("names starting with an underscore cannot be imported")
		}

		alias := ""

		if p.isName(constant.KeywordAlias) {
			p.next()
			alias = p.expect(constant.TokenKindName, "").Text
		}

		result.Names = append(result.Names, name)
		result.Aliases = append(result.Aliases, alias)

		if p.contextFollows() {
			result.Context = p.importContext(false)

			return result
		}

		if !p.isOperator(constant.CommaSign) {
			return result
		}
	}
}

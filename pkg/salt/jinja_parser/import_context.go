package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) importContext(fallback bool) bool {
	if (p.isName(constant.KeywordWith) || p.isName(constant.KeywordWithout)) &&
		p.isAhead(1, constant.TokenKindName, constant.KeywordContext) {
		result := p.next().Text == constant.KeywordWith
		p.next()

		return result
	}

	return fallback
}

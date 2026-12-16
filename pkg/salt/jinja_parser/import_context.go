package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) importContext(fallback bool) bool {
	if (p.isName(constant.KeywordInclusion) || p.isName(constant.KeywordExclusion)) &&
		p.isAhead(1, constant.TokenKindName, constant.KeywordContext) {
		result := p.next().Text == constant.KeywordInclusion
		p.next()

		return result
	}

	return fallback
}

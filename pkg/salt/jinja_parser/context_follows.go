package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) contextFollows() bool {
	return (p.isName(constant.KeywordWith) || p.isName(constant.KeywordWithout)) &&
		p.isAhead(1, constant.TokenKindName, constant.KeywordContext)
}

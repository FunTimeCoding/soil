package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) isName(text string) bool {
	return p.is(constant.TokenKindName, text)
}

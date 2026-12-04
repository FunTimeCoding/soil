package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) isOperator(text string) bool {
	return p.is(constant.TokenKindOperator, text)
}

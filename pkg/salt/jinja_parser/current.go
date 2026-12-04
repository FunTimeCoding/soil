package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/types/token"

func (p *Parser) current() *token.Token {
	return p.ahead(0)
}

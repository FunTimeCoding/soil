package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/types/token"

func (p *Parser) next() *token.Token {
	result := p.current()

	if result == nil {
		p.fail("unexpected end of template")
	}

	p.position++

	return result
}

package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/types/token"

func (p *Parser) ahead(offset int) *token.Token {
	if p.position+offset >= len(p.tokens) {
		return nil
	}

	return p.tokens[p.position+offset]
}

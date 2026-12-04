package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/types/token"

func New(tokens []*token.Token) *Parser {
	return &Parser{tokens: tokens}
}

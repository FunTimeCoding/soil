package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/types/token"

type Parser struct {
	tokens   []*token.Token
	position int
}

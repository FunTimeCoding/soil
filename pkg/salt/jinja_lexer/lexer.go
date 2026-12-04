package jinja_lexer

import "github.com/funtimecoding/soil/pkg/salt/types/token"

type Lexer struct {
	source   []rune
	offset   int
	line     int
	column   int
	trimNext bool
	brackets []string
	result   []*token.Token
}

package jinja_lexer

import "github.com/funtimecoding/soil/pkg/errors/validation"

func (l *Lexer) invalid(message string) error {
	return validation.New("line %d column %d: %s", l.line, l.column, message)
}

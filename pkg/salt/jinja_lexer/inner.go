package jinja_lexer

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"unicode"
)

func (l *Lexer) inner() error {
	r := l.source[l.offset]

	switch {
	case unicode.IsLetter(r) || r == constant.Underscore:
		l.name()
	case unicode.IsDigit(r):
		l.number()
	case r == constant.SingleQuote || r == constant.DoubleQuote:
		return l.stringLiteral(r)
	default:
		if !l.operator() {
			return l.invalid(fmt.Sprintf("unexpected %q", r))
		}
	}

	return nil
}

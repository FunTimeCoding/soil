package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"unicode"
)

func (l *Lexer) digits(start int) int {
	end := start

	for end < len(l.source) &&
		(unicode.IsDigit(l.source[end]) ||
			l.source[end] == constant.Underscore) {
		end++
	}

	return end
}

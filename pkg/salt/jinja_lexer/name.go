package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"unicode"
)

func (l *Lexer) name() {
	end := l.offset

	for end < len(l.source) {
		r := l.source[end]

		if !unicode.IsLetter(r) && !unicode.IsDigit(r) &&
			r != constant.Underscore {
			break
		}

		end++
	}

	l.emitAndAdvance(constant.TokenKindName, string(l.source[l.offset:end]))
}

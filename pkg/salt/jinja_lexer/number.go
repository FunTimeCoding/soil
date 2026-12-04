package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"unicode"
)

func (l *Lexer) number() {
	end := l.digits(l.offset)
	kind := constant.TokenKindInteger

	if end+1 < len(l.source) &&
		l.source[end] == constant.DecimalPoint &&
		unicode.IsDigit(l.source[end+1]) {
		end = l.digits(end + 1)
		kind = constant.TokenKindFloat
	}

	l.emitAndAdvance(kind, string(l.source[l.offset:end]))
}

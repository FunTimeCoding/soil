package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
)

func (l *Lexer) stringLiteral(quote rune) error {
	var b strings.Builder

	for end := l.offset + 1; end < len(l.source); end++ {
		r := l.source[end]

		switch {
		case r == quote:
			line, column := l.line, l.column
			l.advance(end + 1 - l.offset)
			l.emit(constant.TokenKindString, b.String(), line, column)

			return nil
		case r == constant.Backslash && end+1 < len(l.source):
			end++
			b.WriteString(escaped(l.source[end]))
		default:
			b.WriteRune(r)
		}
	}

	return l.invalid("string not closed")
}

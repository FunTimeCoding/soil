package jinja_lexer

import "unicode"

func (l *Lexer) skipSpace() {
	for l.offset < len(l.source) && unicode.IsSpace(l.source[l.offset]) {
		l.advance(1)
	}
}

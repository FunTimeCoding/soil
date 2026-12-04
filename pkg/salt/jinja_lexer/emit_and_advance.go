package jinja_lexer

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (l *Lexer) emitAndAdvance(
	kind constant.TokenKind,
	text string,
) {
	l.emit(kind, text, l.line, l.column)
	l.advance(len([]rune(text)))
}

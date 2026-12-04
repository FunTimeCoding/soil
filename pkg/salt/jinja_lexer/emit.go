package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/token"
)

func (l *Lexer) emit(
	kind constant.TokenKind,
	text string,
	line int,
	column int,
) {
	l.result = append(l.result, token.New(kind, text, line, column))
}

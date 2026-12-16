package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (l *Lexer) emitMarked(
	kind constant.TokenKind,
	delimiter string,
	length int,
) {
	text := delimiter

	for _, m := range []string{constant.TrimMarker, constant.KeepMarker} {
		if l.hasMarker(l.offset+length, m) {
			text = join.Empty(text, m)
		}
	}

	l.emitAndAdvance(kind, text)
}

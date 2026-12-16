package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (l *Lexer) tag(
	begin string,
	end string,
	beginKind constant.TokenKind,
	endKind constant.TokenKind,
) error {
	l.emitMarked(beginKind, begin, len(begin))
	l.brackets = nil

	for {
		l.skipSpace()

		if l.offset >= len(l.source) {
			return l.invalid(join.Empty(begin, " not closed"))
		}

		if len(l.brackets) == 0 {
			if l.hasMarker(l.offset, join.Empty(constant.TrimMarker, end)) {
				l.trimNext = true
				l.emitAndAdvance(endKind, join.Empty(constant.TrimMarker, end))

				return nil
			}

			if l.hasMarker(l.offset, join.Empty(constant.KeepMarker, end)) {
				l.emitAndAdvance(endKind, join.Empty(constant.KeepMarker, end))

				return nil
			}

			if l.hasMarker(l.offset, end) {
				l.emitAndAdvance(endKind, end)

				return nil
			}
		}

		if e := l.inner(); e != nil {
			return e
		}
	}
}

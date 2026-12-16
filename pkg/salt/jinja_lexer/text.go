package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
	"unicode"
)

func (l *Lexer) text() string {
	end, opener := l.nextOpener()
	content := string(l.source[l.offset:end])

	if l.trimNext {
		trimmed := strings.TrimLeftFunc(content, unicode.IsSpace)
		l.advance(len([]rune(content)) - len([]rune(trimmed)))
		content = trimmed
		l.trimNext = false
	}

	switch {
	case opener == "":
		content = strings.TrimSuffix(content, string(constant.LineBreak))
	case l.hasMarker(end+len(opener), constant.TrimMarker):
		content = strings.TrimRightFunc(content, unicode.IsSpace)
	}

	if content != "" {
		l.emit(constant.TokenKindText, content, l.line, l.column)
	}

	l.advance(end - l.offset)

	return opener
}

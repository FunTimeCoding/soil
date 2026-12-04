package jinja_lexer

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (l *Lexer) comment() error {
	l.advance(len(constant.CommentBegin))

	for i := l.offset; i < len(l.source); i++ {
		if !l.markerAt(i, constant.CommentEnd) {
			continue
		}

		l.trimNext = i > l.offset && l.markerAt(i-1, constant.TrimMarker)
		l.advance(i + len(constant.CommentEnd) - l.offset)

		return nil
	}

	return l.invalid("comment not closed")
}

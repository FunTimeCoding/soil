package jinja_lexer

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (l *Lexer) advance(count int) {
	for range count {
		if l.source[l.offset] == constant.LineBreak {
			l.line++
			l.column = 1
		} else {
			l.column++
		}

		l.offset++
	}
}

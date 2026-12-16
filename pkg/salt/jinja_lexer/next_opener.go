package jinja_lexer

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (l *Lexer) nextOpener() (int, string) {
	for i := l.offset; i < len(l.source); i++ {
		for _, o := range []string{
			constant.BlockBegin,
			constant.VariableBegin,
			constant.CommentBegin,
		} {
			if l.hasMarker(i, o) {
				return i, o
			}
		}
	}

	return len(l.source), ""
}

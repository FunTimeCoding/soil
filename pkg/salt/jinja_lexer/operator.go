package jinja_lexer

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (l *Lexer) operator() bool {
	for _, o := range constant.Operators {
		if !l.hasMarker(l.offset, o) {
			continue
		}

		if closer, opens := constant.OpeningBrackets[o]; opens {
			l.brackets = append(l.brackets, closer)
		} else if n := len(l.brackets); n > 0 && l.brackets[n-1] == o {
			l.brackets = l.brackets[:n-1]
		}

		l.emitAndAdvance(constant.TokenKindOperator, o)

		return true
	}

	return false
}

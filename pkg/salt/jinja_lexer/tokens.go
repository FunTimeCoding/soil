package jinja_lexer

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/token"
)

func (l *Lexer) Tokens() ([]*token.Token, error) {
	for {
		var e error

		switch l.text() {
		case constant.CommentBegin:
			e = l.comment()
		case constant.BlockBegin:
			e = l.tag(
				constant.BlockBegin,
				constant.BlockEnd,
				constant.TokenKindBlockBegin,
				constant.TokenKindBlockEnd,
			)
		case constant.VariableBegin:
			e = l.tag(
				constant.VariableBegin,
				constant.VariableEnd,
				constant.TokenKindVariableBegin,
				constant.TokenKindVariableEnd,
			)
		default:
			return l.result, nil
		}

		if e != nil {
			return nil, e
		}
	}
}

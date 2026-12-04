package token

import "github.com/funtimecoding/soil/pkg/salt/constant"

func New(
	kind constant.TokenKind,
	text string,
	line int,
	column int,
) *Token {
	return &Token{Kind: kind, Text: text, Line: line, Column: column}
}

package token

import "github.com/funtimecoding/soil/pkg/salt/constant"

type Token struct {
	Kind   constant.TokenKind
	Text   string
	Line   int
	Column int
}

package jinja_lexer

import "github.com/funtimecoding/soil/pkg/salt/constant"

func escaped(r rune) string {
	if e, known := constant.Escapes[r]; known {
		return string(e)
	}

	return string([]rune{constant.Backslash, r})
}

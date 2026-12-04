package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"unicode"
)

func withoutComment(text string) string {
	var quote rune
	previous := ' '

	for i, c := range text {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == constant.SingleQuote || c == constant.DoubleQuote:
			if unicode.IsSpace(previous) || previous == ':' || previous == '-' ||
				previous == '[' || previous == ',' {
				quote = c
			}
		case c == constant.CommentMarker && unicode.IsSpace(previous):
			return text[:i]
		}

		previous = c
	}

	return text
}

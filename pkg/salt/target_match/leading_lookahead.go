package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
)

func leadingLookahead(pattern string) (string, string, bool) {
	rest, found := strings.CutPrefix(pattern, constant.LookaheadOpen)

	if !found {
		return "", "", false
	}

	depth := 1
	class := false

	for i := 0; i < len(rest); i++ {
		switch c := rest[i]; {
		case c == '\\':
			i++
		case class:
			class = c != ']'
		case c == '[':
			class = true
		case c == '(':
			depth++
		case c == ')':
			depth--

			if depth == 0 {
				return rest[:i], rest[i+1:], true
			}
		}
	}

	return "", "", false
}

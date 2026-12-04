package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"regexp"
	"strings"
)

func globMatch(
	pattern string,
	value string,
) bool {
	var b strings.Builder
	b.WriteString("^")
	runes := []rune(pattern)

	for i := 0; i < len(runes); i++ {
		switch c := runes[i]; c {
		case '*':
			b.WriteString("(?s:.*)")
		case '?':
			b.WriteString("(?s:.)")
		case '[':
			end := classEnd(runes, i)

			if end < 0 {
				b.WriteString(`\[`)

				continue
			}

			class := strings.ReplaceAll(string(runes[i+1:end]), `\`, `\\`)

			switch {
			case strings.HasPrefix(class, "!"):
				class = join.Empty("^", class[1:])
			case strings.HasPrefix(class, "^"),
				strings.HasPrefix(class, constant.BracketOpen):
				class = join.Empty(`\`, class)
			}

			b.WriteString(
				join.Empty(constant.BracketOpen, class, constant.BracketClose),
			)
			i = end
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}

	b.WriteString("$")
	expression, e := regexp.Compile(b.String())

	return e == nil && expression.MatchString(value)
}

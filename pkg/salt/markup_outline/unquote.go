package markup_outline

import "strings"

func Unquote(value string) string {
	trimmed := strings.TrimSpace(value)

	for _, quote := range []string{`'`, `"`} {
		if len(trimmed) >= 2 &&
			strings.HasPrefix(trimmed, quote) &&
			strings.HasSuffix(trimmed, quote) {
			return trimmed[1 : len(trimmed)-1]
		}
	}

	return trimmed
}

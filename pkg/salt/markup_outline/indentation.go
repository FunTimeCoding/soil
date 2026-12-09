package markup_outline

import "strings"

func indentation(text string) int {
	return len(text) - len(strings.TrimLeft(text, " "))
}

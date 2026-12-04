package markup_outline

import "strings"

func indentOf(text string) int {
	return len(text) - len(strings.TrimLeft(text, " "))
}

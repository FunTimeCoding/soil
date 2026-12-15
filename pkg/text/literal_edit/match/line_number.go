package match

import "strings"

func lineNumber(
	content string,
	offset int,
) int {
	return strings.Count(content[:offset], "\n") + 1
}

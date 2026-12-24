package memory_reference

import (
	lintConstant "github.com/funtimecoding/soil/pkg/lint/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"strings"
)

func Paths(
	content string,
	bases []string,
) []string {
	var result []string

	for line := range strings.SplitSeq(content, stringsConstant.Unix) {
		parts := strings.Split(line, string(lintConstant.Backtick))

		for i, part := range parts {
			if i%2 == 0 || i == len(parts)-1 {
				continue
			}

			result = append(result, spanPaths(part, bases)...)
		}
	}

	return result
}

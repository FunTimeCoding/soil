package target

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func matches(
	terms []string,
	fields ...string,
) bool {
	haystack := strings.ToLower(join.Space(fields...))

	for _, t := range terms {
		if !strings.Contains(haystack, t) {
			return false
		}
	}

	return true
}

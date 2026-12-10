package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"strings"
)

func braceList(value string) bool {
	for rest := value; ; {
		open := strings.Index(rest, constant.BraceOpen)

		if open < 0 {
			return false
		}

		rest = rest[open+1:]
		end := strings.Index(rest, constant.BraceClose)

		if end < 0 {
			return false
		}

		inside := rest[:end]

		if strings.Contains(inside, constant.BraceListSeparator) ||
			strings.Contains(inside, constant.BraceRangeSeparator) {
			return true
		}
	}
}

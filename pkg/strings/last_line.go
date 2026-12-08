package strings

import (
	"github.com/funtimecoding/soil/pkg/strings/constant"
	"slices"
	"strings"
)

func LastLine(s string) string {
	lines := strings.Split(s, constant.Unix)

	for _, line := range slices.Backward(lines) {
		if l := strings.TrimSpace(line); l != "" {
			return line
		}
	}

	return ""
}

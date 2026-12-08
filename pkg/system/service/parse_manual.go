package service

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"strings"
)

func ParseManual(output string) map[string]bool {
	result := make(map[string]bool)

	for line := range strings.SplitSeq(output, stringsConstant.Unix) {
		if name := strings.TrimSpace(line); name != "" {
			result[name] = true
		}
	}

	return result
}

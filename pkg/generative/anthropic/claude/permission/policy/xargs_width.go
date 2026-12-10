package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"slices"
	"strings"
)

func xargsWidth(option string) int {
	if slices.Contains(constant.XargsFlags, option) {
		return 1
	}

	for _, o := range constant.XargsCountOptions {
		if option == o {
			return 2
		}

		count := strings.TrimPrefix(option, o)

		if count != option && count != "" &&
			strings.Trim(count, "0123456789") == "" {
			return 1
		}
	}

	return 0
}

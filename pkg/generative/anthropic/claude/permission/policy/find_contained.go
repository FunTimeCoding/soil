package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
	"slices"
	"strings"
)

func (w *Walk) findContained(arguments []*syntax.Word) bool {
	for i := 0; i < len(arguments); i++ {
		value, okay := w.resolve(arguments[i])

		if !okay {
			return false
		}

		if slices.Contains(constant.FindExecutors, value) {
			end := i + 1

			for end < len(arguments) && !findTerminator(arguments[end]) {
				end++
			}

			if end == len(arguments) || end == i+1 ||
				!w.invoke(arguments[i+1:end]) {
				return false
			}

			i = end

			continue
		}

		for _, o := range constant.FindEscapes {
			if strings.HasPrefix(value, o) {
				return false
			}
		}
	}

	return true
}

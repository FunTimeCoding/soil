package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
	"slices"
	"strings"
)

func (w *Walk) gitLeading(
	words []string,
	arguments []*syntax.Word,
) int {
	i := 1
	directed := false

	for i < len(words) && strings.HasPrefix(words[i], constant.OptionPrefix) {
		switch {
		case slices.Contains(constant.GitLeadingFlags, words[i]):
			i++
		case words[i] == constant.DirectoryFlag && !directed &&
			i+1 < len(words) && w.trusted(arguments[i+1]):
			directed = true
			i += 2
		default:
			return 0
		}
	}

	return i - 1
}

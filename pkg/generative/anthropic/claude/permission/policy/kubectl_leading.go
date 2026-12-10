package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"slices"
	"strings"
)

func kubectlLeading(words []string) int {
	i := 1

	for i < len(words) && strings.HasPrefix(words[i], constant.OptionPrefix) {
		name, _, attached := strings.Cut(words[i], "=")

		switch {
		case slices.Contains(constant.KubectlLeadingFlags, words[i]):
			i++
		case slices.Contains(constant.KubectlLeadingOptions, name) && attached:
			i++
		case slices.Contains(constant.KubectlLeadingOptions, words[i]) &&
			i+1 < len(words):
			i += 2
		default:
			return 0
		}
	}

	return i - 1
}

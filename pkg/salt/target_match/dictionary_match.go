package target_match

import "github.com/funtimecoding/soil/pkg/salt/constant"

func dictionaryMatch(
	dict map[string]any,
	pattern string,
	regex bool,
	delimiter string,
) bool {
	if pattern == constant.StarSign {
		return true
	}

	if _, found := dict[pattern]; found {
		return true
	}

	for key := range dict {
		if scalarMatch(key, pattern, regex) {
			return true
		}
	}

	return subdictionaryMatch(dict, pattern, regex, delimiter)
}

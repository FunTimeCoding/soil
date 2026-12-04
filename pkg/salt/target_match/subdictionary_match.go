package target_match

import "strings"

func subdictionaryMatch(
	values map[string]any,
	expression string,
	regex bool,
	delimiter string,
) bool {
	splits := strings.Split(expression, delimiter)

	for i := len(splits) - 1; i > 0; i-- {
		value, found := pathLookup(
			values,
			strings.Join(splits[:i], delimiter),
			delimiter,
		)

		if found && valueMatch(
			value,
			strings.Join(splits[i:], delimiter),
			regex,
			delimiter,
		) {
			return true
		}
	}

	return false
}

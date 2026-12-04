package target_match

func valueMatch(
	value any,
	pattern string,
	regex bool,
	delimiter string,
) bool {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			if valueMatch(item, pattern, regex, delimiter) {
				return true
			}
		}

		return false
	case map[string]any:
		return dictionaryMatch(v, pattern, regex, delimiter)
	}

	return scalarMatch(value, pattern, regex)
}

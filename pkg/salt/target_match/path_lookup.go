package target_match

import "strings"

func pathLookup(
	values map[string]any,
	key string,
	delimiter string,
) (any, bool) {
	var current any = values

	for part := range strings.SplitSeq(key, delimiter) {
		var found bool

		switch level := current.(type) {
		case map[string]any:
			current, found = level[part]
		case []any:
			current, found = listElement(level, part)
		}

		if !found {
			return nil, false
		}
	}

	return current, true
}

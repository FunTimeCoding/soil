package target_match

import "strconv"

func listElement(
	list []any,
	part string,
) (any, bool) {
	index, e := strconv.Atoi(part)

	if e != nil {
		for _, item := range list {
			if embedded, isMap := item.(map[string]any); isMap {
				if value, found := embedded[part]; found {
					return value, true
				}
			}
		}

		return nil, false
	}

	if index < 0 {
		index += len(list)
	}

	if index < 0 || index >= len(list) {
		return nil, false
	}

	return list[index], true
}

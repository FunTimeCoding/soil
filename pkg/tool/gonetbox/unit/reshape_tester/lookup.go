package reshape_tester

func lookup(
	v any,
	keys []string,
) (any, bool) {
	result := v

	for _, k := range keys {
		object, okay := result.(map[string]any)

		if !okay {
			return nil, false
		}

		result, okay = object[k]

		if !okay {
			return nil, false
		}
	}

	return result, true
}

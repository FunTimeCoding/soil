package notation

func dropValue(
	a any,
	key string,
) any {
	switch t := a.(type) {
	case map[string]any:
		delete(t, key)

		for k, value := range t {
			t[k] = dropValue(value, key)
		}

		return t
	case []any:
		for i, value := range t {
			t[i] = dropValue(value, key)
		}

		return t
	}

	return a
}

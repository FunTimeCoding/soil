package mock_client

func listed(v any) []string {
	var result []string

	switch t := v.(type) {
	case []any:
		for _, s := range t {
			if text, okay := s.(string); okay {
				result = append(result, text)
			}
		}
	case []string:
		result = append(result, t...)
	}

	return result
}

package page_cursor

func split(header string) []string {
	var result []string
	inside := false
	start := 0

	for i, r := range header {
		switch {
		case r == '<':
			inside = true
		case r == '>':
			inside = false
		case r == ',' && !inside:
			result = append(result, header[start:i])
			start = i + 1
		}
	}

	return append(result, header[start:])
}

package page_cursor

import "strings"

func parse(s string) *entry {
	parts := strings.Split(s, ";")
	result := &entry{
		target:     strings.Trim(strings.TrimSpace(parts[0]), "<>"),
		parameters: map[string]string{},
	}

	for _, p := range parts[1:] {
		key, value, found := strings.Cut(p, "=")

		if !found {
			continue
		}

		result.parameters[strings.TrimSpace(key)] = strings.Trim(
			strings.TrimSpace(value),
			`"`,
		)
	}

	return result
}

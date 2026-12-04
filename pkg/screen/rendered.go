package screen

import "strings"

func (s *Screen) rendered() []string {
	result := make([]string, s.rows)

	for r, line := range s.cells {
		result[r] = strings.TrimRight(string(line), " ")
	}

	return result
}

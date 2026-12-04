package jinja_tester

import "fmt"

func (s *Tester) Positions(name string) []string {
	s.t.Helper()
	result := []string{}

	for _, k := range s.Tokens(name) {
		result = append(
			result,
			fmt.Sprintf("%s %d:%d", k.Text, k.Line, k.Column),
		)
	}

	return result
}

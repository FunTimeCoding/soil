package jinja_tester

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (s *Tester) Texts(
	name string,
	kind constant.TokenKind,
) []string {
	s.t.Helper()
	result := []string{}

	for _, k := range s.Tokens(name) {
		if k.Kind == kind {
			result = append(result, k.Text)
		}
	}

	return result
}

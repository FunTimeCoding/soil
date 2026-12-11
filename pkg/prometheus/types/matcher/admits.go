package matcher

import "github.com/funtimecoding/soil/pkg/prometheus/constant"

func (m *Matcher) Admits(value string) bool {
	switch m.Type {
	case constant.MatchEqual:
		return value == m.Value
	case constant.MatchNotEqual:
		return value != m.Value
	case constant.MatchRegex:
		return m.matches(value)
	case constant.MatchNotRegex:
		return !m.matches(value)
	}

	return true
}

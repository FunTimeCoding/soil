package system_selection

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/score_minimum"

func (s *Selection) WithMinimum(m score_minimum.Minimum) *Selection {
	result := s.clone()
	result.Minimum = m

	return result
}

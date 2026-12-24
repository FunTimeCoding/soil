package system

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_result"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_selection"
)

func (s *Service) Selected(
	x context.Context,
	selection *system_selection.Selection,
) ([]*system_result.Detail, error) {
	if e := selection.Check(); e != nil {
		return nil, e
	}

	details, e := s.Details(x)

	if e != nil {
		return nil, e
	}

	result := make([]*system_result.Detail, 0, len(details))

	for _, d := range details {
		if selection.Matches(d.Summary) {
			result = append(result, d)
		}
	}

	return result, nil
}

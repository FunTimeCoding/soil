package system

import (
	"cmp"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/score_minimum"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_result"
	"slices"
)

func (s *Service) Summaries(x context.Context, m score_minimum.Minimum) ([]*system_result.Summary, error) {
	if e := m.Check(); e != nil {
		return nil, e
	}

	details, e := s.Details(x)

	if e != nil {
		return nil, e
	}

	result := make([]*system_result.Summary, 0, len(details))

	for _, d := range details {
		if m.Admits(d.Summary.TopScore) {
			result = append(result, d.Summary)
		}
	}

	slices.SortFunc(
		result,
		func(a *system_result.Summary, b *system_result.Summary) int {
			return cmp.Or(
				cmp.Compare(a.Priority, b.Priority),
				cmp.Compare(b.Findings, a.Findings),
				cmp.Compare(a.Name, b.Name),
			)
		},
	)

	return result, nil
}

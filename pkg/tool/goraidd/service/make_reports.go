package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (s *Service) MakeReports(x context.Context) []error {
	raids, e := s.store.ReportCandidates(x)

	if e != nil {
		return []error{e}
	}

	var result []error

	for _, r := range raids {
		if x.Err() != nil {
			break
		}

		names, available, f := s.raidLogs(x, r.Identifier)

		if f != nil {
			return append(result, f)
		}

		if !available && r.ReportRequestTime == nil {
			continue
		}

		if g := s.makeReport(x, &r, names); g != nil {
			result = append(result, g)

			if unavailable.Is(g) {
				break
			}
		}
	}

	return result
}

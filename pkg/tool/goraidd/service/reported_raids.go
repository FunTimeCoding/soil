package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
)

func (s *Service) ReportedRaids(x context.Context) (map[string]raid.Raid, error) {
	raids, e := s.store.ReportedRaids(x)

	if e != nil {
		return nil, e
	}

	result := make(map[string]raid.Raid, len(raids))

	for _, r := range raids {
		result[r.Report] = r
	}

	return result, nil
}

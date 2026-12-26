package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
)

func (s *Service) Collect(x context.Context) ([]*outcome.Outcome, error) {
	i, e := s.loadIndex(x)

	if e != nil {
		return nil, e
	}

	s.hostIndex.Store(i)
	var result []*outcome.Outcome

	for _, c := range s.collectors {
		result = append(result, s.collectSource(x, c, i))
	}

	for _, c := range s.endpoints {
		result = append(result, s.collectEndpoints(x, c))
	}

	if s.lease != nil {
		result = append(result, s.collectLeases(x, i))
	}

	return result, nil
}

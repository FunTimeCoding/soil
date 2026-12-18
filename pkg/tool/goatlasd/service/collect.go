package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
)

func (s *Service) Collect(x context.Context) ([]*outcome.Outcome, error) {
	g, e := s.loadIndex(x)

	if e != nil {
		return nil, e
	}

	s.gazetteer.Store(g)
	var result []*outcome.Outcome

	for _, c := range s.collectors {
		result = append(result, s.collectSource(x, c, g))
	}

	if s.lease != nil {
		result = append(result, s.collectLeases(x, g))
	}

	return result, nil
}

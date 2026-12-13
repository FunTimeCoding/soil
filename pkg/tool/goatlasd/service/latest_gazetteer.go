package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/gazetteer"
)

func (s *Service) latestGazetteer(
	x context.Context,
) (*gazetteer.Gazetteer, error) {
	if g := s.gazetteer.Load(); g != nil {
		return g, nil
	}

	g, e := s.loadGazetteer(x)

	if e != nil {
		return nil, e
	}

	s.gazetteer.Store(g)

	return g, nil
}

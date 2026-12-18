package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/host_index"
)

func (s *Service) latestIndex(x context.Context) (*host_index.Index, error) {
	if g := s.gazetteer.Load(); g != nil {
		return g, nil
	}

	g, e := s.loadIndex(x)

	if e != nil {
		return nil, e
	}

	s.gazetteer.Store(g)

	return g, nil
}

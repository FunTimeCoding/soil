package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
)

func (s *Service) latestIndex(x context.Context) (*host_index.Index, error) {
	if i := s.hostIndex.Load(); i != nil {
		return i, nil
	}

	i, e := s.loadIndex(x)

	if e != nil {
		return nil, e
	}

	s.hostIndex.Store(i)

	return i, nil
}

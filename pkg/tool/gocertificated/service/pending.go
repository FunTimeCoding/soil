package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/change"
)

func (s *Service) Pending(x context.Context) ([]*change.Change, error) {
	result, e := s.store.Unpublished(x)

	if e != nil {
		return nil, e
	}

	return s.publisher.Changes(result)
}

package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/change"
)

func (s *Service) Pending(x context.Context) ([]*change.Change, error) {
	if !s.Publishes() {
		return nil, not_configured.Format(constant.PublisherMissing)
	}

	result, e := s.store.Unpublished(x)

	if e != nil {
		return nil, e
	}

	return s.publisher.Changes(result)
}

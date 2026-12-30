package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
)

func (s *Service) AuthorityRequests(x context.Context) ([]authority_request.Request, error) {
	return s.store.AuthorityRequests(x)
}

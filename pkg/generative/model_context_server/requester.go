package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func (s *Server) Requester(t *testing.T) *requester.Requester {
	result := s.bareRequester(s.pool.ExchangeClient()).WithAuthorizer(
		bearer.New(constant.ModelContextTestToken),
	)
	t.Cleanup(result.Close)

	return result
}

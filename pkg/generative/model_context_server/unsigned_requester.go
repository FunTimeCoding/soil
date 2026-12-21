package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/web/requester"
	"testing"
)

func (s *Server) UnsignedRequester(t *testing.T) *requester.Requester {
	result := s.bareRequester(s.pool.ExchangeClient())
	t.Cleanup(result.Close)

	return result
}

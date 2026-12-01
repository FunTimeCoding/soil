package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"testing"
)

func (s *Server) Status(
	t *testing.T,
	target string,
) int {
	t.Helper()
	r := s.exchange(t, s.UnsignedRequester(t), s.Target(target))
	errors.PanicClose(r.Body)

	return r.StatusCode
}

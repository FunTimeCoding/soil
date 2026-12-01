package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"testing"
)

func (s *Server) VerifyStatus(
	t *testing.T,
	path string,
	status int,
) {
	t.Helper()
	r := s.exchange(t, s.UnsignedRequester(t), s.Target(path))
	defer errors.PanicClose(r.Body)
	assert.Integer(t, status, r.StatusCode)
}

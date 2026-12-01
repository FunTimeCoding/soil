package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
	"testing"
)

func (s *Server) VerifyOpen(
	t *testing.T,
	path string,
) {
	t.Helper()
	r := s.exchange(t, s.UnsignedRequester(t), s.Target(path))
	defer errors.PanicClose(r.Body)
	assert.True(t, r.StatusCode != http.StatusUnauthorized)
}

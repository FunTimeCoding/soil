package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
	"testing"
)

func (s *Server) VerifyGuarded(
	t *testing.T,
	path string,
) {
	t.Helper()
	s.VerifyStatus(t, path, http.StatusUnauthorized)
	r := s.exchange(t, s.Requester(t), s.Target(path))
	defer errors.PanicClose(r.Body)
	assert.True(t, r.StatusCode != http.StatusUnauthorized)
}

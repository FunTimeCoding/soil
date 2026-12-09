package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
	"testing"
)

func (s *Server) VerifyFreshSession(
	t *testing.T,
	path string,
) {
	t.Helper()
	bare := s.exchange(
		t,
		s.UnsignedRequester(t),
		s.Target(path).StopAtRedirect(),
	)
	errors.PanicClose(bare.Body)
	assert.Integer(t, http.StatusFound, bare.StatusCode)
	r := s.exchange(t, s.Requester(t), s.Target(path).StopAtRedirect())
	defer errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusFound, r.StatusCode)
}

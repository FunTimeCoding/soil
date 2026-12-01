package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"testing"
)

func (s *Server) VerifyOpenPost(
	t *testing.T,
	path string,
) {
	t.Helper()
	r := s.exchange(
		t,
		s.UnsignedRequester(t),
		s.Target(path).
			WithMethod(http.MethodPost).
			WithBody(webConstant.Object, []byte("{}")),
	)
	defer errors.PanicClose(r.Body)
	assert.True(t, r.StatusCode != http.StatusUnauthorized)
}

package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"testing"
)

func (s *Server) VerifyFavicon(t *testing.T) {
	t.Helper()
	r := s.exchange(
		t,
		s.UnsignedRequester(t),
		s.Target(webConstant.FaviconPath),
	)
	defer errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusOK, r.StatusCode)
	assert.String(t, "image/png", r.Header.Get(webConstant.ContentTypeHeader))
}

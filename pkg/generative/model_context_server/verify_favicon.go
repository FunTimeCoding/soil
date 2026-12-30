package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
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
	assert.String(
		t,
		"image/svg+xml",
		r.Header.Get(webConstant.ContentTypeHeader),
	)
	assert.StringContains(t, "<svg", string(system.ReadAll(r.Body)))
}

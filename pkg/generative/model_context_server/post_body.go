package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
	"testing"
)

func (s *Server) PostBody(
	t *testing.T,
	target string,
	form url.Values,
) string {
	t.Helper()
	r := s.exchange(
		t,
		s.UnsignedRequester(t),
		s.Target(target).
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(form.Encode())),
	)
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(t, f)

	return string(b)
}

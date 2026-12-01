package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
	"testing"
)

func (s *Server) PostStatus(
	t *testing.T,
	target string,
	form url.Values,
) int {
	t.Helper()
	r := s.exchange(
		t,
		s.UnsignedRequester(t),
		s.Target(target).
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(form.Encode())),
	)
	errors.PanicClose(r.Body)

	return r.StatusCode
}

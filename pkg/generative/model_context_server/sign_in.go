package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
	"testing"
)

func (s *Server) SignIn(t *testing.T) *http.Cookie {
	t.Helper()

	if s.signer == nil {
		t.Fatal("sign-in on a server without sign-on")
	}

	r := s.UnsignedRequester(t)
	start := s.exchange(t, r, s.Target(webConstant.SignInPath).StopAtRedirect())
	errors.PanicClose(start.Body)
	assert.Integer(t, http.StatusFound, start.StatusCode)
	provider := s.exchange(
		t,
		r,
		request.Absolute(start.Header.Get("Location")).StopAtRedirect(),
	)
	errors.PanicClose(provider.Body)
	assert.Integer(t, http.StatusFound, provider.StatusCode)
	callback := s.exchange(
		t,
		r,
		request.Absolute(provider.Header.Get("Location")).
			WithCookie(
				responseCookie(t, start, webConstant.AuthorizationFlowCookie),
			).
			StopAtRedirect(),
	)
	errors.PanicClose(callback.Body)
	assert.Integer(t, http.StatusFound, callback.StatusCode)

	return responseCookie(t, callback, webConstant.AuthorizationUserCookie)
}

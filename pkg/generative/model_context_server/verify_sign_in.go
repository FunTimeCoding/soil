package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"testing"
)

func (s *Server) VerifySignIn(t *testing.T) {
	t.Helper()
	r := s.exchange(
		t,
		s.UnsignedRequester(t),
		s.Target(webConstant.SignInPath).StopAtRedirect(),
	)
	defer errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusFound, r.StatusCode)

	for _, k := range r.Cookies() {
		if k.Name == webConstant.AuthorizationFlowCookie {
			return
		}
	}

	t.Fatalf("%s set no authorization flow cookie", webConstant.SignInPath)
}

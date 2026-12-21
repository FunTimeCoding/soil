package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"testing"
)

func (s *Server) SignedTarget(
	t *testing.T,
	path string,
) *request.Request {
	t.Helper()

	if s.signer == nil {
		t.Fatal("signed target on a server without authentication")
	}

	return s.Target(path).WithCookie(s.signer.UserCookie(s.User))
}

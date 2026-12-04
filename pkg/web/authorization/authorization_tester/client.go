package authorization_tester

import (
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
)

func Client(
	t *testing.T,
	callback string,
) *client.Client {
	t.Helper()
	s := identity_server.New(t)
	r := s.Register(callback)

	return client.New(
		s.Issuer(),
		r.Identifier,
		r.Secret,
		constant.SignInPath,
		r.Redirect,
		client.DeriveKey("secret"),
	)
}

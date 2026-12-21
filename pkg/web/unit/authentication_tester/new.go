package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/web/authorization/relying_server"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"testing"
)

func New(
	t *testing.T,
	o ...identity_server.Option,
) *Tester {
	t.Helper()
	p := identity_server.New(t, o...)

	return &Tester{
		Provider: p,
		Party: relying_server.New(
			t,
			p.Issuer(),
			func(callback string) (string, string) {
				r := p.Register(callback)

				return r.Identifier, r.Secret
			},
			certificate_tester.New(t),
		),
		t: t,
	}
}

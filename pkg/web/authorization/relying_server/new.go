package relying_server

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/route"
	"testing"
)

func New(
	t *testing.T,
	issuer string,
	register func(callback string) (string, string),
	certificate *certificate_tester.Certificate,
) *Server {
	t.Helper()
	result := &Server{Reporter: memory.New(), t: t}
	var port int
	port, result.listener = system.ClaimPort()
	t.Cleanup(result.release)
	callback := locator.New(constant.Localhost).
		Port(port).
		Path(constant.CallbackPath).
		String()
	identifier, secret := register(callback)
	c := client.New(
		issuer,
		identifier,
		secret,
		constant.LoginPath,
		callback,
		client.DeriveKey("relying-party"),
	).WithReporter(result.Reporter).
		WithAuthenticated(result.record).
		WithTrust(certificate.Roots())
	t.Cleanup(c.Close)
	result.client = c
	result.served = model_context_server.New(
		t,
		option.New(""),
		model_context_server.WithListener(result.listener),
		model_context_server.WithSecure(certificate),
	)
	result.served.Serve(
		func(g *guard.Mux) {
			c.Mount(g)
			g.Session(route.Get(constant.RootPattern), subjectPage)
			g.FreshSession(
				route.Get(constant.FixtureFreshPath),
				constant.FixtureFreshWithin,
				subjectPage,
			)
			g.FreshSession(
				route.Post(constant.FixtureFreshPath),
				constant.FixtureFreshWithin,
				subjectPage,
			)
		},
	)

	return result
}

package model_context_server

import (
	"context"
	"crypto/tls"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/web/authorization/authorization_tester"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Server) Serve(setup func(*guard.Mux)) {
	s.t.Helper()

	if s.Mounted() {
		panic("model context server served twice")
	}

	if s.signOn {
		s.signer = authorization_tester.Client(s.t, s.callback)
	}

	p, n := s.claim()

	if s.certificate != nil {
		n = tls.NewListener(n, s.certificate.Configuration())
	}

	v := server.New(identity.Example(), s.web, memory.New(), setup).
		WithListener(n)

	if s.shutdown > 0 {
		v.WithShutdownTimeout(s.shutdown)
	}

	b := lifecycle.New(logger.New(context.Background())).WithServer(v)
	b.Run(s.t.Context())
	assert.Listen(s.t, p)
	s.Port = p
	s.Lifecycle = b
}

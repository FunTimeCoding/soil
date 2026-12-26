package model_context_server

import (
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

	if s.authentication {
		s.signer = authorization_tester.Client(s.t, s.callback)
	}

	p, n := s.claim()

	if s.certificate != nil {
		c := s.certificate.Configuration()
		c.NextProtos = []string{"h2", "http/1.1"}
		n = tls.NewListener(n, c)
	}

	v := server.New(identity.Example(), s.web, memory.New(), setup).
		WithListener(n).
		WithMiddleware(s.middleware...)

	if s.shutdown > 0 {
		v.WithShutdownTimeout(s.shutdown)
	}

	if s.writeTimeout > 0 {
		v.WithProtected().WithWriteTimeout(s.writeTimeout)
	}

	b := lifecycle.New(logger.New(s.t.Context())).WithServer(v)
	b.Run(s.t.Context())
	assert.Listen(s.t, p)
	s.Port = p
	s.Lifecycle = b
}

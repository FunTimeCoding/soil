package base

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/daemon"
	"github.com/prometheus/client_golang/prometheus"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon == nil {
		s.registry = prometheus.NewRegistry()
		s.daemon = daemon.New(
			s.t.Context(),
			s.Option,
			logger.New(s.t.Context()),
			s.Reporter,
			mock_recorder.New(),
			s.registry,
		)
		s.t.Cleanup(s.daemon.Close)
	}

	return s.daemon
}

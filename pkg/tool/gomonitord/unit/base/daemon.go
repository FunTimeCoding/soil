package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/daemon"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon == nil {
		s.daemon = daemon.New(
			s.t.Context(),
			s.option,
			logger.New(s.t.Context()),
			memory.New(),
			mock_recorder.New(),
		)
		s.t.Cleanup(s.daemon.Close)
	}

	return s.daemon
}

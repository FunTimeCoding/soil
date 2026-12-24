package base

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/daemon"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon == nil {
		s.daemon = daemon.New(
			s.t.Context(),
			s.option,
			logger.New(s.t.Context()),
			s.Reporter,
			mock_recorder.New(),
		)
		s.t.Cleanup(s.daemon.Close)
		s.Client.Start(s.t.Context())
	}

	return s.daemon
}

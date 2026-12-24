package base

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/daemon"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon != nil {
		return s.daemon
	}

	s.daemon = daemon.New(
		s.t.Context(),
		s.option,
		logger.New(s.t.Context()),
		s.Reporter,
		mock_recorder.New(),
		metric.New(),
	)
	s.t.Cleanup(s.daemon.Close)

	return s.daemon
}

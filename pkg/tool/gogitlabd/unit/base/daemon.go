package base

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/daemon"
	"github.com/prometheus/client_golang/prometheus"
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
		prometheus.NewRegistry(),
	)
	s.t.Cleanup(s.daemon.Close)

	return s.daemon
}

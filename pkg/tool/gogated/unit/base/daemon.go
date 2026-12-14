package base

import (
	"context"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gogated/daemon"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon != nil {
		return s.daemon
	}

	s.daemon = daemon.New(
		s.option,
		logger.New(context.Background()),
		s.Reporter,
		mock_recorder.New(),
	)
	s.t.Cleanup(s.daemon.Close)

	return s.daemon
}

package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/daemon"
)

func (s *Server) Served() *model_context_server.Server {
	s.t.Helper()

	if !s.served.Mounted() {
		s.served.Mount(
			daemon.New(
				s.option,
				logger.New(s.t.Context()),
				s.Reporter,
				mock_recorder.New(),
			),
		)
	}

	return s.served
}

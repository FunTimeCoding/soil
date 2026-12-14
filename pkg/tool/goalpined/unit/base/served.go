package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/daemon"
)

func (s *Server) Served() *model_context_server.Server {
	s.t.Helper()

	if !s.served.Mounted() {
		d := daemon.New(
			s.Option,
			logger.New(s.t.Context()),
			s.Reporter,
			mock_recorder.New(),
		)
		s.t.Cleanup(d.Close)
		s.served.Mount(d)
	}

	return s.served
}

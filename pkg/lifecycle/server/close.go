package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web"
)

func (s *Server) Close() {
	if s.http != nil {
		web.GracefulShutdown(
			context.WithoutCancel(s.started),
			s.http,
			s.shutdown,
			s.verbose,
		)
	}

	if s.listener != nil {
		errors.LogReclose(s.listener)
	}

	s.release()
}

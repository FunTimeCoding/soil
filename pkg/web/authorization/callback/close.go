package callback

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func (s *Server) Close() {
	web.GracefulShutdown(
		context.WithoutCancel(s.parent),
		s.server,
		constant.ShutdownTimeout,
		s.verbose,
	)
}

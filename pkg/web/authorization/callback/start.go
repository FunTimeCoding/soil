package callback

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/web"
)

func (s *Server) Start(x context.Context) {
	if s.verbose {
		console.Format("callback server running on port %d\n", s.port)
	}

	web.ServeAsynchronous(s.server)
}

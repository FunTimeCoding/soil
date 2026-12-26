package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/service"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/band_instance"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func New(
	s *service.Service,
	i *band_instance.Inventory,
	r face.Reporter,
	t face.Recorder,
) *Server {
	result := &Server{service: s, inventory: i, reporter: r}
	result.interfaceTree = server.HandlerFromMux(
		server.NewStrictHandler(
			result,
			[]server.StrictMiddlewareFunc{
				web.RecordingMiddleware[server.StrictHandlerFunc](t),
			},
		),
		http.NewServeMux(),
	)

	return result
}

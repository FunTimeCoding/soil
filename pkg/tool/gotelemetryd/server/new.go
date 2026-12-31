package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/usage"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func New(
	v *usage.Service,
	r face.Reporter,
	t face.Recorder,
) *Server {
	result := &Server{usage: v, reporter: r}
	result.interfaceTree = server.HandlerFromMux(
		server.NewStrictHandler(
			result,
			[]server.StrictMiddlewareFunc{
				web.RecordingMiddleware[server.StrictHandlerFunc](
					t,
					constant.IngestOperation,
				),
			},
		),
		http.NewServeMux(),
	)

	return result
}

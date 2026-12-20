package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/check"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/diff"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/module"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/usage"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func New(
	c *usage.Service,
	k *check.Service,
	d *diff.Service,
	m *module.Service,
	w *workspace.Service,
	y *symbol.Service,
	r face.Reporter,
	t face.Recorder,
) *Server {
	result := &Server{
		usage:     c,
		check:     k,
		diff:      d,
		module:    m,
		workspace: w,
		symbol:    y,
		reporter:  r,
	}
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

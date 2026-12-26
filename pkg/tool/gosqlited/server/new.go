package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func New(
	c *catalog.Service,
	q *query.Service,
	b *backup.Service,
	i *sqlite_instance.Inventory,
	r face.Reporter,
	t face.Recorder,
) *Server {
	result := &Server{
		catalog:   c,
		query:     q,
		backup:    b,
		inventory: i,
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

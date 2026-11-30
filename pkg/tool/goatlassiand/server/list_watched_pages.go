package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
)

func (s *Server) ListWatchedPages(
	_ context.Context,
	_ server.ListWatchedPagesRequestObject,
) (server.ListWatchedPagesResponseObject, error) {
	return server.ListWatchedPages200JSONResponse(
		convert.ConfluencePagesFromPages(s.service.WatchedPages()),
	), nil
}

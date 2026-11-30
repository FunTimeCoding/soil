package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
)

func (s *Server) ListFavoritePages(
	_ context.Context,
	_ server.ListFavoritePagesRequestObject,
) (server.ListFavoritePagesResponseObject, error) {
	return server.ListFavoritePages200JSONResponse(
		convert.ConfluencePagesFromPages(s.service.FavoritePages()),
	), nil
}

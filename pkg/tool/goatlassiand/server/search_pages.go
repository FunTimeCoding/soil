package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) SearchPages(
	x context.Context,
	r server.SearchPagesRequestObject,
) (server.SearchPagesResponseObject, error) {
	result, e := s.service.SearchPages(x, r.Params.Query)

	if forbidden.Is(e) {
		return server.SearchPages403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.SearchPages503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.SearchPages500JSONResponse(*s.answer(x, e)), nil
	}

	return server.SearchPages200JSONResponse(
		convert.ConfluenceResultPages(result),
	), nil
}

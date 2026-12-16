package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetPageChildren(
	x context.Context,
	r server.GetPageChildrenRequestObject,
) (server.GetPageChildrenResponseObject, error) {
	result, e := s.service.PageChildren(x, r.Identifier)

	if forbidden.Is(e) {
		return server.GetPageChildren403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetPageChildren404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetPageChildren503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetPageChildren500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetPageChildren200JSONResponse(
		convert.ConfluencePagesFromPages(result),
	), nil
}

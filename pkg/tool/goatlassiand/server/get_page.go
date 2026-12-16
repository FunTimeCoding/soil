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

func (s *Server) GetPage(
	x context.Context,
	r server.GetPageRequestObject,
) (server.GetPageResponseObject, error) {
	result, e := s.service.Page(x, r.Identifier, false)

	if forbidden.Is(e) {
		return server.GetPage403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetPage404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetPage503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetPage500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetPage200JSONResponse(*convert.ConfluencePageDetail(result)), nil
}

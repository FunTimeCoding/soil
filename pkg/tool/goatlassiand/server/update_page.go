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

func (s *Server) UpdatePage(
	x context.Context,
	r server.UpdatePageRequestObject,
) (server.UpdatePageResponseObject, error) {
	message := ""

	if r.Body.Message != nil {
		message = *r.Body.Message
	}

	result, e := s.service.UpdatePage(
		x,
		r.Identifier,
		r.Body.Title,
		r.Body.Body,
		message,
	)

	if forbidden.Is(e) {
		return server.UpdatePage403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.UpdatePage404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.UpdatePage503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.UpdatePage500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdatePage200JSONResponse(
		*convert.ConfluencePageDetail(result),
	), nil
}

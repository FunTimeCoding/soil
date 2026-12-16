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

func (s *Server) CreatePage(
	x context.Context,
	r server.CreatePageRequestObject,
) (server.CreatePageResponseObject, error) {
	result, e := s.service.CreatePage(
		x,
		r.Body.SpaceIdentifier,
		r.Body.ParentIdentifier,
		r.Body.Title,
		r.Body.Body,
		false,
	)

	if forbidden.Is(e) {
		return server.CreatePage403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.CreatePage404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreatePage503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreatePage500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreatePage201JSONResponse(
		*convert.ConfluencePageDetail(result),
	), nil
}

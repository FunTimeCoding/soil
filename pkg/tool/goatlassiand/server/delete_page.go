package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeletePage(
	x context.Context,
	r server.DeletePageRequestObject,
) (server.DeletePageResponseObject, error) {
	draft := r.Params.Draft != nil && *r.Params.Draft
	e := s.service.DeletePage(x, r.Identifier, draft)

	if forbidden.Is(e) {
		return server.DeletePage403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.DeletePage404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeletePage503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeletePage500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeletePage204Response{}, nil
}

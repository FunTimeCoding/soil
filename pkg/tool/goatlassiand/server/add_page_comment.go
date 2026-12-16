package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AddPageComment(
	x context.Context,
	r server.AddPageCommentRequestObject,
) (server.AddPageCommentResponseObject, error) {
	e := s.service.AddPageComment(x, r.Identifier, r.Body.Body)

	if forbidden.Is(e) {
		return server.AddPageComment403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.AddPageComment404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.AddPageComment503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.AddPageComment500JSONResponse(*s.answer(x, e)), nil
	}

	return server.AddPageComment204Response{}, nil
}

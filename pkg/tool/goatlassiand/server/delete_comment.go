package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteComment(
	x context.Context,
	r server.DeleteCommentRequestObject,
) (server.DeleteCommentResponseObject, error) {
	e := s.service.DeleteComment(x, r.Key, r.Identifier)

	if forbidden.Is(e) {
		return server.DeleteComment403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.DeleteComment404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteComment503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteComment500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteComment204Response{}, nil
}

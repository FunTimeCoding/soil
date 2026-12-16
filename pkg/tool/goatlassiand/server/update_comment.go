package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) UpdateComment(
	x context.Context,
	r server.UpdateCommentRequestObject,
) (server.UpdateCommentResponseObject, error) {
	e := s.service.UpdateComment(x, r.Key, r.Identifier, r.Body.Body)

	if validation.Is(e) {
		return server.UpdateComment400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.UpdateComment403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.UpdateComment404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.UpdateComment503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.UpdateComment500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdateComment204Response{}, nil
}

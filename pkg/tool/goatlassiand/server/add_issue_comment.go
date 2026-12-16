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

func (s *Server) AddIssueComment(
	x context.Context,
	r server.AddIssueCommentRequestObject,
) (server.AddIssueCommentResponseObject, error) {
	e := s.service.Comment(x, r.Key, r.Body.Body)

	if validation.Is(e) {
		return server.AddIssueComment400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.AddIssueComment403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.AddIssueComment404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.AddIssueComment503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.AddIssueComment500JSONResponse(*s.answer(x, e)), nil
	}

	return server.AddIssueComment204Response{}, nil
}

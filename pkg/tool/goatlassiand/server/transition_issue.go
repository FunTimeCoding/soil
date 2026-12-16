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

func (s *Server) TransitionIssue(
	x context.Context,
	r server.TransitionIssueRequestObject,
) (server.TransitionIssueResponseObject, error) {
	e := s.service.Transition(x, r.Key, r.Body.TransitionIdentifier)

	if validation.Is(e) {
		return server.TransitionIssue400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.TransitionIssue403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.TransitionIssue404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.TransitionIssue503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.TransitionIssue500JSONResponse(*s.answer(x, e)), nil
	}

	return server.TransitionIssue204Response{}, nil
}

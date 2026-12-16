package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetTransitions(
	x context.Context,
	r server.GetTransitionsRequestObject,
) (server.GetTransitionsResponseObject, error) {
	transitions, e := s.service.Transitions(x, r.Key)

	if forbidden.Is(e) {
		return server.GetTransitions403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetTransitions404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetTransitions503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetTransitions500JSONResponse(*s.answer(x, e)), nil
	}

	result := make([]*server.JiraTransition, 0, len(transitions))

	for _, t := range transitions {
		a := &server.JiraTransition{Identifier: t.ID, Name: t.Name}

		if t.To.Name != "" {
			a.ToStatus = &t.To.Name
		}

		result = append(result, a)
	}

	return server.GetTransitions200JSONResponse(result), nil
}

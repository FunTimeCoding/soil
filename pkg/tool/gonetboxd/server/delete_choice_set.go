package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteChoiceSet(
	x context.Context,
	r server.DeleteChoiceSetRequestObject,
) (server.DeleteChoiceSetResponseObject, error) {
	e := s.service.DeleteChoiceSet(x, r.Name)

	if not_found.Is(e) {
		return server.DeleteChoiceSet404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.DeleteChoiceSet400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.DeleteChoiceSet409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteChoiceSet503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteChoiceSet500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteChoiceSet204Response{}, nil
}

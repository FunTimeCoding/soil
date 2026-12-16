package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) UpdateChoiceSet(
	x context.Context,
	r server.UpdateChoiceSetRequestObject,
) (server.UpdateChoiceSetResponseObject, error) {
	result, e := s.service.SetChoiceSetChoices(x, r.Name, r.Body.Choices)

	if not_found.Is(e) {
		return server.UpdateChoiceSet404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.UpdateChoiceSet400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.UpdateChoiceSet503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.UpdateChoiceSet500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdateChoiceSet200JSONResponse(*convert.ChoiceSet(result)), nil
}

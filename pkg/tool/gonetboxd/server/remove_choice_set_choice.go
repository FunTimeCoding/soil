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

func (s *Server) RemoveChoiceSetChoice(
	x context.Context,
	r server.RemoveChoiceSetChoiceRequestObject,
) (server.RemoveChoiceSetChoiceResponseObject, error) {
	result, e := s.service.RemoveChoiceSetChoice(x, r.Name, r.Choice)

	if not_found.Is(e) {
		return server.RemoveChoiceSetChoice404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.RemoveChoiceSetChoice400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.RemoveChoiceSetChoice503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.RemoveChoiceSetChoice500JSONResponse(*s.answer(x, e)), nil
	}

	return server.RemoveChoiceSetChoice200JSONResponse(
		*convert.ChoiceSet(result),
	), nil
}

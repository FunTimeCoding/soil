package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func (s *Server) AddChoiceSetChoice(
	x context.Context,
	r server.AddChoiceSetChoiceRequestObject,
) (server.AddChoiceSetChoiceResponseObject, error) {
	result, e := s.service.AddChoiceSetChoice(x, r.Name, r.Choice)

	if not_found.Is(e) {
		return server.AddChoiceSetChoice404JSONResponse(*clientError(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.AddChoiceSetChoice400JSONResponse(*clientError(e)), nil
	}

	if unavailable.Is(e) {
		return server.AddChoiceSetChoice503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.AddChoiceSetChoice500JSONResponse(*s.answer(x, e)), nil
	}

	return server.AddChoiceSetChoice200JSONResponse(
		*convert.ChoiceSet(result),
	), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateTag(
	x context.Context,
	r server.CreateTagRequestObject,
) (server.CreateTagResponseObject, error) {
	t, e := s.service.CreateTag(x, r.Body.Name)

	if validation.Is(e) {
		return server.CreateTag400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateTag503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateTag500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateTag201JSONResponse{
		Identifier: t.Identifier,
		Name:       t.Name,
	}, nil
}

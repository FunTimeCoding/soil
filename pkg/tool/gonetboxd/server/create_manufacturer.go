package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateManufacturer(
	x context.Context,
	r server.CreateManufacturerRequestObject,
) (server.CreateManufacturerResponseObject, error) {
	m, e := s.service.CreateManufacturer(x, r.Body.Name)

	if validation.Is(e) {
		return server.CreateManufacturer400JSONResponse(*error_response.New(e)),
			nil
	}

	if unavailable.Is(e) {
		return server.CreateManufacturer503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateManufacturer500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateManufacturer201JSONResponse{
		Identifier: m.Identifier,
		Name:       m.Name,
	}, nil
}

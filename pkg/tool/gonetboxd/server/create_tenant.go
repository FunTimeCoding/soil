package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func (s *Server) CreateTenant(
	x context.Context,
	r server.CreateTenantRequestObject,
) (server.CreateTenantResponseObject, error) {
	t, e := s.service.CreateTenant(x, r.Body.Name)

	if validation.Is(e) {
		return server.CreateTenant400JSONResponse(*clientError(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateTenant503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.CreateTenant500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateTenant201JSONResponse{
		Identifier: t.Identifier,
		Name:       t.Name,
	}, nil
}

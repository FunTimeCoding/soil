package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateMachine(
	x context.Context,
	r server.CreateMachineRequestObject,
) (server.CreateMachineResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.CreateMachine404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.CreateMachine400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateMachine500JSONResponse(*s.answer(x, e)), nil
	}

	m := convertCreateMachine(r.Body)
	identifier, e := s.service.CreateMachine(x, instance, m)

	switch {
	case validation.Is(e):
		return server.CreateMachine400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.CreateMachine404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.CreateMachine403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.CreateMachine503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.CreateMachine500JSONResponse(*s.answer(x, e)), nil
	}

	status := "created"

	return server.CreateMachine200JSONResponse{
		Identifier: int64(identifier),
		Status:     &status,
	}, nil
}

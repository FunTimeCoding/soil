package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateInterface(
	x context.Context,
	r server.CreateInterfaceRequestObject,
) (server.CreateInterfaceResponseObject, error) {
	address := ""

	if r.Body.PhysicalAddress != nil {
		address = *r.Body.PhysicalAddress
	}

	i, e := s.service.CreateInterface(
		x,
		r.Name,
		r.Body.Name,
		r.Body.Type,
		address,
		r.Body.ManagementOnly != nil && *r.Body.ManagementOnly,
	)

	if not_found.Is(e) {
		return server.CreateInterface404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreateInterface400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateInterface503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateInterface500JSONResponse(*s.answer(x, e)), nil
	}

	result := server.Interface{Identifier: i.Identifier, Name: i.Name}

	if i.Type != "" {
		t := string(i.Type)
		result.Type = &t
	}

	return server.CreateInterface201JSONResponse(result), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateList(
	x context.Context,
	r server.CreateListRequestObject,
) (server.CreateListResponseObject, error) {
	description := ""

	if r.Body.Description != nil {
		description = *r.Body.Description
	}

	result, f := s.service.CreateList(x, r.Body.Name, description)

	if validation.Is(f) {
		return server.CreateList400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.CreateList403JSONResponse(*error_response.New(f)), nil
	}

	if conflict.Is(f) {
		return server.CreateList409JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.CreateList503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.CreateList500JSONResponse(*s.answer(x, f)), nil
	}

	return server.CreateList200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Name,
	}, nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) EditList(
	x context.Context,
	r server.EditListRequestObject,
) (server.EditListResponseObject, error) {
	patch := map[string]any{}

	if r.Body.Name != nil {
		patch["name"] = *r.Body.Name
	}

	if r.Body.Description != nil {
		patch["description"] = *r.Body.Description
	}

	result, f := s.service.UpdateList(x, int(r.Identifier), patch)

	if not_found.Is(f) {
		return server.EditList404JSONResponse(*error_response.New(f)), nil
	}

	if validation.Is(f) {
		return server.EditList400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.EditList403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.EditList503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.EditList500JSONResponse(*s.answer(x, f)), nil
	}

	return server.EditList200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Name,
	}, nil
}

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

func (s *Server) EditTag(
	x context.Context,
	r server.EditTagRequestObject,
) (server.EditTagResponseObject, error) {
	patch := map[string]any{}

	if r.Body.Name != nil {
		patch["name"] = *r.Body.Name
	}

	result, f := s.service.UpdateTag(x, int(r.Identifier), patch)

	if not_found.Is(f) {
		return server.EditTag404JSONResponse(*error_response.New(f)), nil
	}

	if validation.Is(f) {
		return server.EditTag400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.EditTag403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.EditTag503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.EditTag500JSONResponse(*s.answer(x, f)), nil
	}

	return server.EditTag200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Name,
	}, nil
}

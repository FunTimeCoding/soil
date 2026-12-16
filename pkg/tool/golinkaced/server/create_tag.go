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

func (s *Server) CreateTag(
	x context.Context,
	r server.CreateTagRequestObject,
) (server.CreateTagResponseObject, error) {
	result, f := s.service.CreateTag(x, r.Body.Name)

	if validation.Is(f) {
		return server.CreateTag400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.CreateTag403JSONResponse(*error_response.New(f)), nil
	}

	if conflict.Is(f) {
		return server.CreateTag409JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.CreateTag503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.CreateTag500JSONResponse(*s.answer(x, f)), nil
	}

	return server.CreateTag200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Name,
	}, nil
}

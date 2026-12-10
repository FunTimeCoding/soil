package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
)

func (s *Server) RemoveTag(
	x context.Context,
	r server.RemoveTagRequestObject,
) (server.RemoveTagResponseObject, error) {
	result, f := s.service.RemoveTag(x, int(r.Identifier), r.Body.Name)

	if not_found.Is(f) {
		return server.RemoveTag404JSONResponse{Error: f.Error()}, nil
	}

	if forbidden.Is(f) {
		return server.RemoveTag403JSONResponse{Error: f.Error()}, nil
	}

	if unavailable.Is(f) {
		return server.RemoveTag503JSONResponse{Error: f.Error()}, nil
	}

	if f != nil {
		return server.RemoveTag500JSONResponse(*s.answer(x, f)), nil
	}

	return server.RemoveTag200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Title,
		Link:       result.Link,
	}, nil
}

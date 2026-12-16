package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RemoveTag(
	x context.Context,
	r server.RemoveTagRequestObject,
) (server.RemoveTagResponseObject, error) {
	result, f := s.service.RemoveTag(x, int(r.Identifier), r.Body.Name)

	if not_found.Is(f) {
		return server.RemoveTag404JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.RemoveTag403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.RemoveTag503JSONResponse(*error_response.New(f)), nil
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

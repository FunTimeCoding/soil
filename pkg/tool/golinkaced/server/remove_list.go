package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RemoveList(
	x context.Context,
	r server.RemoveListRequestObject,
) (server.RemoveListResponseObject, error) {
	result, f := s.service.RemoveList(x, int(r.Identifier), r.Body.Name)

	if not_found.Is(f) {
		return server.RemoveList404JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.RemoveList403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.RemoveList503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.RemoveList500JSONResponse(*s.answer(x, f)), nil
	}

	return server.RemoveList200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Title,
		Link:       result.Link,
	}, nil
}

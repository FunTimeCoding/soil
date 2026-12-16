package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AppendTag(
	x context.Context,
	r server.AppendTagRequestObject,
) (server.AppendTagResponseObject, error) {
	result, f := s.service.AppendTag(x, int(r.Identifier), r.Body.Name)

	if not_found.Is(f) {
		return server.AppendTag404JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.AppendTag403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.AppendTag503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.AppendTag500JSONResponse(*s.answer(x, f)), nil
	}

	return server.AppendTag200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Title,
		Link:       result.Link,
	}, nil
}

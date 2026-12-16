package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AppendList(
	x context.Context,
	r server.AppendListRequestObject,
) (server.AppendListResponseObject, error) {
	result, f := s.service.AppendList(x, int(r.Identifier), r.Body.Name)

	if not_found.Is(f) {
		return server.AppendList404JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.AppendList403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.AppendList503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.AppendList500JSONResponse(*s.answer(x, f)), nil
	}

	return server.AppendList200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Title,
		Link:       result.Link,
	}, nil
}

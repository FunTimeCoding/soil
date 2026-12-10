package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
)

func (s *Server) DeleteList(
	x context.Context,
	r server.DeleteListRequestObject,
) (server.DeleteListResponseObject, error) {
	e := s.service.DeleteList(x, int(r.Identifier))

	if not_found.Is(e) {
		return server.DeleteList404JSONResponse{Error: e.Error()}, nil
	}

	if forbidden.Is(e) {
		return server.DeleteList403JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.DeleteList503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.DeleteList500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteList200Response{}, nil
}

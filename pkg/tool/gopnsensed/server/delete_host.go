package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/server"
)

func (s *Server) DeleteHost(
	x context.Context,
	r server.DeleteHostRequestObject,
) (server.DeleteHostResponseObject, error) {
	e := s.service.DeleteHost(x, r.Identifier, apply(r.Params.Apply))

	if not_found.Is(e) {
		return server.DeleteHost404JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.DeleteHost503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.DeleteHost500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteHost204Response{}, nil
}

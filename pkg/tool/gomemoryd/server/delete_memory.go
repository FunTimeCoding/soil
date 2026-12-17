package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteMemory(
	x context.Context,
	r server.DeleteMemoryRequestObject,
) (server.DeleteMemoryResponseObject, error) {
	source := ""

	if r.Params.Source != nil {
		source = *r.Params.Source
	}

	e := s.service.ForgetMemory(x, r.Identifier, source)

	if not_found.Is(e) {
		return server.DeleteMemory404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteMemory500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteMemory200JSONResponse{Identifier: r.Identifier}, nil
}

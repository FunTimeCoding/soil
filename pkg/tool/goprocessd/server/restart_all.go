package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RestartAll(
	x context.Context,
	_ server.RestartAllRequestObject,
) (server.RestartAllResponseObject, error) {
	count, e := s.service.RestartAll()

	if e != nil {
		return server.RestartAll409JSONResponse(*error_response.New(e)), nil
	}

	return server.RestartAll200JSONResponse{Count: count}, nil
}

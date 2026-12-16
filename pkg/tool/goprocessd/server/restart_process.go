package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RestartProcess(
	x context.Context,
	r server.RestartProcessRequestObject,
) (server.RestartProcessResponseObject, error) {
	e := s.service.Restart(r.Name)

	if not_found.Is(e) {
		return server.RestartProcess404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RestartProcess500JSONResponse(*s.answer(x, e)), nil
	}

	return server.RestartProcess204Response{}, nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) StopProcess(
	x context.Context,
	r server.StopProcessRequestObject,
) (server.StopProcessResponseObject, error) {
	e := s.service.Stop(r.Name)

	if not_found.Is(e) {
		return server.StopProcess404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.StopProcess500JSONResponse(*s.answer(x, e)), nil
	}

	return server.StopProcess204Response{}, nil
}

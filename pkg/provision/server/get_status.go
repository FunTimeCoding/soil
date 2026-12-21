package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/generated/server"
)

func (s *Server) GetStatus(
	x context.Context,
	_ server.GetStatusRequestObject,
) (server.GetStatusResponseObject, error) {
	v, e := s.runner.Status(x)

	if e != nil {
		return server.GetStatus500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetStatus200JSONResponse(statusAnswer(v)), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/provision/generated/server"
)

func (s *Server) DeletePause(
	x context.Context,
	_ server.DeletePauseRequestObject,
) (server.DeletePauseResponseObject, error) {
	if e := s.runner.Resume(x); e != nil {
		if unavailable.Is(e) {
			return server.DeletePause503JSONResponse{Error: e.Error()}, nil
		}

		return server.DeletePause500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeletePause204Response{}, nil
}

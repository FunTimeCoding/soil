package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/provision/generated/server"
)

func (s *Server) PostPause(
	x context.Context,
	r server.PostPauseRequestObject,
) (server.PostPauseResponseObject, error) {
	p, e := s.runner.Pause(x, r.Body.Reason, r.Body.End)

	if e != nil {
		if validation.Is(e) {
			return server.PostPause400JSONResponse{Error: e.Error()}, nil
		}

		if unavailable.Is(e) {
			return server.PostPause503JSONResponse{Error: e.Error()}, nil
		}

		return server.PostPause500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostPause200JSONResponse(*pauseAnswer(p)), nil
}

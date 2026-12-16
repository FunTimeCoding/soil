package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PlaybackCommand(
	x context.Context,
	r server.PlaybackCommandRequestObject,
) (server.PlaybackCommandResponseObject, error) {
	var seek int64

	if r.Body.SeekPositionTicks != nil {
		seek = *r.Body.SeekPositionTicks
	}

	e := s.service.PlaybackCommand(x, r.Identifier, r.Body.Command, seek)

	if validation.Is(e) {
		return server.PlaybackCommand400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.PlaybackCommand404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.PlaybackCommand503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PlaybackCommand500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PlaybackCommand204Response{}, nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AnnouncePowerState(
	x context.Context,
	r server.AnnouncePowerStateRequestObject,
) (server.AnnouncePowerStateResponseObject, error) {
	e := s.service.Announce(
		context.WithoutCancel(x),
		r.Host,
		string(r.Body.State),
		r.Body.StartTime,
	)

	if validation.Is(e) {
		return server.AnnouncePowerState400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.AnnouncePowerState404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.AnnouncePowerState503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.AnnouncePowerState500JSONResponse(*s.answer(x, e)), nil
	}

	return server.AnnouncePowerState204Response{}, nil
}

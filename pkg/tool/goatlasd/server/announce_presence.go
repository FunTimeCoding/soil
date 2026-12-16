package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AnnouncePresence(
	x context.Context,
	r server.AnnouncePresenceRequestObject,
) (server.AnnouncePresenceResponseObject, error) {
	e := s.service.Announce(x, r.Place, string(r.Body.State), r.Body.Since)

	if validation.Is(e) {
		return server.AnnouncePresence400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.AnnouncePresence404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.AnnouncePresence503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.AnnouncePresence500JSONResponse(*s.answer(x, e)), nil
	}

	return server.AnnouncePresence204Response{}, nil
}

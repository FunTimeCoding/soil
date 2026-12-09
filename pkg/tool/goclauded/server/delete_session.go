package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) DeleteSession(
	x context.Context,
	r server.DeleteSessionRequestObject,
) (server.DeleteSessionResponseObject, error) {
	if e := s.roster.ReleaseCallsign(r.Callsign); e != nil {
		return server.DeleteSession500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteSession200Response{}, nil
}

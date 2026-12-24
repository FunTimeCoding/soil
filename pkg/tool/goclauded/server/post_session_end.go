package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) PostSessionEnd(
	x context.Context,
	r server.PostSessionEndRequestObject,
) (server.PostSessionEndResponseObject, error) {
	reason := ""

	if r.Body.Reason != nil {
		reason = *r.Body.Reason
	}

	if e := s.roster.CloseSession(x, r.Body.Session, reason); e != nil {
		return server.PostSessionEnd500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostSessionEnd200Response{}, nil
}

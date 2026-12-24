package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) PostTurnEnd(
	x context.Context,
	r server.PostTurnEndRequestObject,
) (server.PostTurnEndResponseObject, error) {
	if e := s.roster.StampTurnEnd(x, r.Body.Session); e != nil {
		return server.PostTurnEnd500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostTurnEnd200Response{}, nil
}

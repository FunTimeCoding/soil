package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) GetSessionCruise(
	x context.Context,
	r server.GetSessionCruiseRequestObject,
) (server.GetSessionCruiseResponseObject, error) {
	c, e := s.cruise.Setting(x, r.Identifier)

	if e != nil {
		return server.GetSessionCruise500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetSessionCruise200JSONResponse(
		cruiseResponse(c, s.cruise.Grace(c)),
	), nil
}

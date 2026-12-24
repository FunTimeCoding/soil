package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostSessionCruise(
	x context.Context,
	r server.PostSessionCruiseRequestObject,
) (server.PostSessionCruiseResponseObject, error) {
	if e := s.cruise.Set(x, r.Identifier, r.Body.Grace); e != nil {
		if refusal.Is(e) {
			return server.PostSessionCruise400JSONResponse(
				*error_response.New(e),
			), nil
		}

		return server.PostSessionCruise500JSONResponse(*s.answer(x, e)), nil
	}

	c, f := s.cruise.Setting(x, r.Identifier)

	if f != nil {
		return server.PostSessionCruise500JSONResponse(*s.answer(x, f)), nil
	}

	return server.PostSessionCruise200JSONResponse(
		cruiseResponse(c, s.cruise.Grace(c)),
	), nil
}

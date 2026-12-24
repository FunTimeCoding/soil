package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) PostReservation(
	x context.Context,
	r server.PostReservationRequestObject,
) (server.PostReservationResponseObject, error) {
	resumed := ""

	if r.Body.Session != nil {
		resumed = *r.Body.Session
	}

	callsign, e := s.roster.ReserveCallsign(x, resumed)

	if e != nil {
		return server.PostReservation500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostReservation200JSONResponse{Callsign: callsign}, nil
}

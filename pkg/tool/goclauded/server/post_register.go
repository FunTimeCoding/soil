package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) PostRegister(
	x context.Context,
	r server.PostRegisterRequestObject,
) (server.PostRegisterResponseObject, error) {
	reserved := ""

	if r.Body.Callsign != nil {
		reserved = *r.Body.Callsign
	}

	result, e := s.roster.RegisterReserved(x, r.Body.Session, reserved)

	if e != nil {
		return server.PostRegister500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostRegister200JSONResponse{Callsign: result.Callsign}, nil
}

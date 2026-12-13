package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
)

func (s *Server) ListPresences(
	x context.Context,
	_ server.ListPresencesRequestObject,
) (server.ListPresencesResponseObject, error) {
	v, e := s.service.Presences()

	if e != nil {
		return server.ListPresences500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListPresences200JSONResponse(convert.PresenceSlice(v)), nil
}

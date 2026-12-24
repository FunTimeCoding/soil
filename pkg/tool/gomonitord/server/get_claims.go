package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/convert"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/generated/server"
)

func (s *Server) GetClaims(
	x context.Context,
	_ server.GetClaimsRequestObject,
) (server.GetClaimsResponseObject, error) {
	v, e := s.service.Claims(x)

	if e != nil {
		return server.GetClaims500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetClaims200JSONResponse(convert.Claims(v)), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetGear(
	x context.Context,
	_ server.GetGearRequestObject,
) (server.GetGearResponseObject, error) {
	result, e := s.service.UserGear(x)

	if forbidden.Is(e) {
		return server.GetGear403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetGear503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetGear500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetGear200JSONResponse(*convert.Gear(result)), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateTunnel(
	x context.Context,
	r server.CreateTunnelRequestObject,
) (server.CreateTunnelResponseObject, error) {
	t, e := s.service.CreateTunnel(
		x,
		r.Body.Name,
		r.Body.Encapsulation,
		r.Body.Group,
	)

	if validation.Is(e) {
		return server.CreateTunnel400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateTunnel503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateTunnel500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateTunnel201JSONResponse(*convert.Tunnel(t)), nil
}

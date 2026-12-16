package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateDeviceTunnelTermination(
	x context.Context,
	r server.CreateDeviceTunnelTerminationRequestObject,
) (server.CreateDeviceTunnelTerminationResponseObject, error) {
	t, e := s.service.CreateDeviceTunnelTermination(
		x,
		r.Name,
		r.Body.Tunnel,
		r.Body.Interface,
		r.Body.Role,
	)

	if not_found.Is(e) {
		return server.CreateDeviceTunnelTermination404JSONResponse(
				*error_response.New(e),
			),
			nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreateDeviceTunnelTermination400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.CreateDeviceTunnelTermination503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.CreateDeviceTunnelTermination500JSONResponse(
				*s.answer(x, e),
			),
			nil
	}

	return server.CreateDeviceTunnelTermination201JSONResponse(
			*convert.TunnelTermination(t),
		),
		nil
}

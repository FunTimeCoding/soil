package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ReconfigureDnsmasq(
	x context.Context,
	_ server.ReconfigureDnsmasqRequestObject,
) (server.ReconfigureDnsmasqResponseObject, error) {
	e := s.service.ReconfigureDnsmasq(x)

	if unavailable.Is(e) {
		return server.ReconfigureDnsmasq503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ReconfigureDnsmasq500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ReconfigureDnsmasq204Response{}, nil
}

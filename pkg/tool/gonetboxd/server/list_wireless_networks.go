package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListWirelessNetworks(
	x context.Context,
	_ server.ListWirelessNetworksRequestObject,
) (server.ListWirelessNetworksResponseObject, error) {
	networks, e := s.service.WirelessNetworks(x)

	if unavailable.Is(e) {
		return server.ListWirelessNetworks503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.ListWirelessNetworks500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListWirelessNetworks200JSONResponse(
			convert.WirelessNetworks(networks),
		),
		nil
}

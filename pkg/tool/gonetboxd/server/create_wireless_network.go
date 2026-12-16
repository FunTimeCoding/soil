package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateWirelessNetwork(
	x context.Context,
	r server.CreateWirelessNetworkRequestObject,
) (server.CreateWirelessNetworkResponseObject, error) {
	result, e := s.service.CreateWirelessNetwork(x, r.Body.Name)

	if validation.Is(e) {
		return server.CreateWirelessNetwork400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.CreateWirelessNetwork503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.CreateWirelessNetwork500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateWirelessNetwork201JSONResponse(
			*convert.WirelessNetwork(result),
		),
		nil
}

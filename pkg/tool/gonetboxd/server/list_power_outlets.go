package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListPowerOutlets(
	x context.Context,
	r server.ListPowerOutletsRequestObject,
) (server.ListPowerOutletsResponseObject, error) {
	outlets, e := s.service.DevicePowerOutlets(x, r.Name)

	if ambiguous.Is(e) {
		return server.ListPowerOutlets400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.ListPowerOutlets404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListPowerOutlets503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListPowerOutlets500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListPowerOutlets200JSONResponse(
		convert.PowerOutlets(outlets),
	), nil
}

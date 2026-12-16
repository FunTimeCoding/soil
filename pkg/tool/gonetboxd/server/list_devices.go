package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListDevices(
	x context.Context,
	r server.ListDevicesRequestObject,
) (server.ListDevicesResponseObject, error) {
	query := ""

	if r.Params.Query != nil {
		query = *r.Params.Query
	}

	devices, grouped, e := s.service.Devices(x, query)

	if unavailable.Is(e) {
		return server.ListDevices503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListDevices500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListDevices200JSONResponse(
			convert.LabeledDevices(devices, grouped),
		),
		nil
}

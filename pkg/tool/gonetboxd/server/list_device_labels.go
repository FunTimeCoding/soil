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

func (s *Server) ListDeviceLabels(
	x context.Context,
	r server.ListDeviceLabelsRequestObject,
) (server.ListDeviceLabelsResponseObject, error) {
	labels, e := s.service.DeviceLabels(x, r.Name)

	if ambiguous.Is(e) {
		return server.ListDeviceLabels400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.ListDeviceLabels404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListDeviceLabels503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListDeviceLabels500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListDeviceLabels200JSONResponse(convert.Labels(labels)), nil
}

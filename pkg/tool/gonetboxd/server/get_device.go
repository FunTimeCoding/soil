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

func (s *Server) GetDevice(
	x context.Context,
	r server.GetDeviceRequestObject,
) (server.GetDeviceResponseObject, error) {
	d, labels, e := s.service.Device(x, r.Name)

	if ambiguous.Is(e) {
		return server.GetDevice400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetDevice404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetDevice503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetDevice500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetDevice200JSONResponse(
		*convert.LabeledDevice(d, labels),
	), nil
}

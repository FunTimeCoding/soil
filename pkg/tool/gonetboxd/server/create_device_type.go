package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateDeviceType(
	x context.Context,
	r server.CreateDeviceTypeRequestObject,
) (server.CreateDeviceTypeResponseObject, error) {
	t, e := s.service.CreateDeviceType(x, r.Body.Model, r.Body.Manufacturer)

	if validation.Is(e) {
		return server.CreateDeviceType400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateDeviceType503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateDeviceType500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateDeviceType201JSONResponse(*convert.DeviceType(t)), nil
}

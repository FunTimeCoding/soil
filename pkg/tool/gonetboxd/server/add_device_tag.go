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

func (s *Server) AddDeviceTag(
	x context.Context,
	r server.AddDeviceTagRequestObject,
) (server.AddDeviceTagResponseObject, error) {
	d, e := s.service.AddTag(x, r.Name, r.Tag)

	if not_found.Is(e) {
		return server.AddDeviceTag404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.AddDeviceTag400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.AddDeviceTag503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.AddDeviceTag500JSONResponse(*s.answer(x, e)), nil
	}

	return server.AddDeviceTag200JSONResponse(*convert.Device(d)), nil
}

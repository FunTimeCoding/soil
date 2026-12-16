package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RemoveDeviceTag(
	x context.Context,
	r server.RemoveDeviceTagRequestObject,
) (server.RemoveDeviceTagResponseObject, error) {
	d, e := s.service.RemoveTag(x, r.Name, r.Tag)

	if not_found.Is(e) {
		return server.RemoveDeviceTag404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.RemoveDeviceTag400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.RemoveDeviceTag409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.RemoveDeviceTag503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RemoveDeviceTag500JSONResponse(*s.answer(x, e)), nil
	}

	return server.RemoveDeviceTag200JSONResponse(*convert.Device(d)), nil
}

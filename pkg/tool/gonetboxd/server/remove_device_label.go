package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RemoveDeviceLabel(
	x context.Context,
	r server.RemoveDeviceLabelRequestObject,
) (server.RemoveDeviceLabelResponseObject, error) {
	e := s.service.RemoveDeviceLabel(x, r.Name, r.Key)

	if not_found.Is(e) {
		return server.RemoveDeviceLabel404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.RemoveDeviceLabel400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.RemoveDeviceLabel409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.RemoveDeviceLabel503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RemoveDeviceLabel500JSONResponse(*s.answer(x, e)), nil
	}

	return server.RemoveDeviceLabel204Response{}, nil
}

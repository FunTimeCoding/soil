package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateCable(
	x context.Context,
	r server.CreateCableRequestObject,
) (server.CreateCableResponseObject, error) {
	result, e := s.service.CreateCable(
		x,
		r.Body.DeviceA,
		r.Body.InterfaceA,
		r.Body.DeviceB,
		r.Body.InterfaceB,
	)

	if validation.Is(e) {
		return server.CreateCable400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateCable503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateCable500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateCable201JSONResponse(*convert.Cable(result)), nil
}

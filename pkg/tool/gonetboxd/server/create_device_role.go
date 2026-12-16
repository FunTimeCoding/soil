package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateDeviceRole(
	x context.Context,
	r server.CreateDeviceRoleRequestObject,
) (server.CreateDeviceRoleResponseObject, error) {
	var virtualMachine bool

	if r.Body.VirtualMachine != nil {
		virtualMachine = *r.Body.VirtualMachine
	}

	role, e := s.service.CreateDeviceRole(x, r.Body.Name, virtualMachine)

	if validation.Is(e) {
		return server.CreateDeviceRole400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateDeviceRole503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateDeviceRole500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateDeviceRole201JSONResponse(*convert.DeviceRole(role)), nil
}

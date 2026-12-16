package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateVirtualMachine(
	x context.Context,
	r server.CreateVirtualMachineRequestObject,
) (server.CreateVirtualMachineResponseObject, error) {
	m, e := s.service.CreateVirtualMachine(x, r.Body.Name, r.Body.Cluster)

	if validation.Is(e) {
		return server.CreateVirtualMachine400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.CreateVirtualMachine503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.CreateVirtualMachine500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateVirtualMachine201JSONResponse(
			*convert.VirtualMachine(m),
		),
		nil
}

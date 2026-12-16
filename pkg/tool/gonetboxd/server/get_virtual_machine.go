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

func (s *Server) GetVirtualMachine(
	x context.Context,
	r server.GetVirtualMachineRequestObject,
) (server.GetVirtualMachineResponseObject, error) {
	m, labels, e := s.service.VirtualMachine(x, r.Name)

	if ambiguous.Is(e) {
		return server.GetVirtualMachine400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetVirtualMachine404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetVirtualMachine503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetVirtualMachine500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetVirtualMachine200JSONResponse(
			*convert.LabeledVirtualMachine(m, labels),
		),
		nil
}

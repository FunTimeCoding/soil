package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) StartMachine(
	x context.Context,
	r server.StartMachineRequestObject,
) (server.StartMachineResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.StartMachine404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.StartMachine400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.StartMachine500JSONResponse(*s.answer(x, e)), nil
	}

	node := ""

	if r.Params.Node != nil {
		node = *r.Params.Node
	}

	task, e := s.service.StartMachine(x, instance, int(r.Identifier), node)

	switch {
	case validation.Is(e):
		return server.StartMachine400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.StartMachine404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.StartMachine403JSONResponse(*error_response.New(e)), nil
	case conflict.Is(e):
		return server.StartMachine409JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.StartMachine503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.StartMachine500JSONResponse(*s.answer(x, e)), nil
	}

	return server.StartMachine200JSONResponse(convert.PowerTaskResult(task)), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListMachines(
	x context.Context,
	r server.ListMachinesRequestObject,
) (server.ListMachinesResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListMachines404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListMachines400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListMachines500JSONResponse(*s.answer(x, e)), nil
	}

	node := ""

	if r.Params.Node != nil {
		node = *r.Params.Node
	}

	machines, e := s.service.ListMachines(x, instance, node)

	switch {
	case validation.Is(e):
		return server.ListMachines400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.ListMachines404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.ListMachines403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.ListMachines503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.ListMachines500JSONResponse(*s.answer(x, e)), nil
	}

	pointers := convert.Machines(machines)
	result := make(server.ListMachines200JSONResponse, len(pointers))

	for i, m := range pointers {
		result[i] = *m
	}

	return result, nil
}

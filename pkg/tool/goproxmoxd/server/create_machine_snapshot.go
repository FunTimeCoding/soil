package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
)

func (s *Server) CreateMachineSnapshot(
	x context.Context,
	r server.CreateMachineSnapshotRequestObject,
) (server.CreateMachineSnapshotResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.CreateMachineSnapshot404JSONResponse(*clientError(e)), nil
	}

	if not_selected.Is(e) {
		return server.CreateMachineSnapshot400JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.CreateMachineSnapshot500JSONResponse(*s.answer(x, e)), nil
	}

	node := ""

	if r.Params.Node != nil {
		node = *r.Params.Node
	}

	taskIdentifier, e := s.service.CreateMachineSnapshot(
		x,
		instance,
		int(r.Identifier),
		node,
		r.Body.Name,
	)

	switch {
	case validation.Is(e):
		return server.CreateMachineSnapshot400JSONResponse(*clientError(e)), nil
	case not_found.Is(e):
		return server.CreateMachineSnapshot404JSONResponse(*clientError(e)), nil
	case forbidden.Is(e):
		return server.CreateMachineSnapshot403JSONResponse(*clientError(e)), nil
	case conflict.Is(e):
		return server.CreateMachineSnapshot409JSONResponse(*clientError(e)), nil
	case unavailable.Is(e):
		return server.CreateMachineSnapshot503JSONResponse(*clientError(e)), nil
	case e != nil:
		return server.CreateMachineSnapshot500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateMachineSnapshot200JSONResponse{TaskId: taskIdentifier}, nil
}

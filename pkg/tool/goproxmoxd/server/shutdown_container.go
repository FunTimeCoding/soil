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
)

func (s *Server) ShutdownContainer(
	x context.Context,
	r server.ShutdownContainerRequestObject,
) (server.ShutdownContainerResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ShutdownContainer404JSONResponse(*clientError(e)), nil
	}

	if not_selected.Is(e) {
		return server.ShutdownContainer400JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.ShutdownContainer500JSONResponse(*s.answer(x, e)), nil
	}

	node := ""

	if r.Params.Node != nil {
		node = *r.Params.Node
	}

	task, e := s.service.ShutdownContainer(x, instance, int(r.Identifier), node)

	switch {
	case validation.Is(e):
		return server.ShutdownContainer400JSONResponse(*clientError(e)), nil
	case not_found.Is(e):
		return server.ShutdownContainer404JSONResponse(*clientError(e)), nil
	case forbidden.Is(e):
		return server.ShutdownContainer403JSONResponse(*clientError(e)), nil
	case conflict.Is(e):
		return server.ShutdownContainer409JSONResponse(*clientError(e)), nil
	case unavailable.Is(e):
		return server.ShutdownContainer503JSONResponse(*clientError(e)), nil
	case e != nil:
		return server.ShutdownContainer500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ShutdownContainer200JSONResponse(
		convert.PowerTaskResult(task),
	), nil
}

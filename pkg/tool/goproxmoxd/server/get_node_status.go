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

func (s *Server) GetNodeStatus(
	x context.Context,
	r server.GetNodeStatusRequestObject,
) (server.GetNodeStatusResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.GetNodeStatus404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.GetNodeStatus400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetNodeStatus500JSONResponse(*s.answer(x, e)), nil
	}

	result, e := s.service.GetNodeStatus(x, instance, r.Name)

	switch {
	case validation.Is(e):
		return server.GetNodeStatus400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.GetNodeStatus404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.GetNodeStatus403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.GetNodeStatus503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.GetNodeStatus500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetNodeStatus200JSONResponse(*convert.NodeStatus(result)), nil
}

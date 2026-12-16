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

func (s *Server) ListNodes(
	x context.Context,
	r server.ListNodesRequestObject,
) (server.ListNodesResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListNodes404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListNodes400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListNodes500JSONResponse(*s.answer(x, e)), nil
	}

	nodes, e := s.service.ListNodes(x, instance)

	switch {
	case validation.Is(e):
		return server.ListNodes400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.ListNodes404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.ListNodes403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.ListNodes503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.ListNodes500JSONResponse(*s.answer(x, e)), nil
	}

	pointers := convert.Nodes(nodes)
	result := make(server.ListNodes200JSONResponse, len(pointers))

	for i, n := range pointers {
		result[i] = *n
	}

	return result, nil
}

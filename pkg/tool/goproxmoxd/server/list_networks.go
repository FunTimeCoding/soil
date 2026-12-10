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
)

func (s *Server) ListNetworks(
	x context.Context,
	r server.ListNetworksRequestObject,
) (server.ListNetworksResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListNetworks404JSONResponse(*clientError(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListNetworks400JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.ListNetworks500JSONResponse(*s.answer(x, e)), nil
	}

	networks, e := s.service.ListNetworks(x, instance, r.Name)

	switch {
	case validation.Is(e):
		return server.ListNetworks400JSONResponse(*clientError(e)), nil
	case not_found.Is(e):
		return server.ListNetworks404JSONResponse(*clientError(e)), nil
	case forbidden.Is(e):
		return server.ListNetworks403JSONResponse(*clientError(e)), nil
	case unavailable.Is(e):
		return server.ListNetworks503JSONResponse(*clientError(e)), nil
	case e != nil:
		return server.ListNetworks500JSONResponse(*s.answer(x, e)), nil
	}

	pointers := convert.Networks(networks)
	result := make(server.ListNetworks200JSONResponse, len(pointers))

	for i, n := range pointers {
		result[i] = *n
	}

	return result, nil
}

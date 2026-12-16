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

func (s *Server) GetContainer(
	x context.Context,
	r server.GetContainerRequestObject,
) (server.GetContainerResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.GetContainer404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.GetContainer400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetContainer500JSONResponse(*s.answer(x, e)), nil
	}

	node := ""

	if r.Params.Node != nil {
		node = *r.Params.Node
	}

	ct, e := s.service.GetContainer(x, instance, int(r.Identifier), node)

	switch {
	case validation.Is(e):
		return server.GetContainer400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.GetContainer404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.GetContainer403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.GetContainer503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.GetContainer500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetContainer200JSONResponse(*convert.ContainerDetail(ct)), nil
}

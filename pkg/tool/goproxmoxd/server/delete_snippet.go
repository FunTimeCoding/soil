package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteSnippet(
	x context.Context,
	r server.DeleteSnippetRequestObject,
) (server.DeleteSnippetResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.DeleteSnippet404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.DeleteSnippet400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteSnippet500JSONResponse(*s.answer(x, e)), nil
	}

	e = s.service.DeleteSnippet(x, instance, r.Name)

	switch {
	case validation.Is(e):
		return server.DeleteSnippet400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.DeleteSnippet404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.DeleteSnippet403JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.DeleteSnippet500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteSnippet200JSONResponse{Status: "deleted"}, nil
}

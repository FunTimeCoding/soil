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

func (s *Server) CreateSnippet(
	x context.Context,
	r server.CreateSnippetRequestObject,
) (server.CreateSnippetResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.CreateSnippet404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.CreateSnippet400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateSnippet500JSONResponse(*s.answer(x, e)), nil
	}

	volume, e := s.service.CreateSnippet(
		x,
		instance,
		r.Body.Name,
		r.Body.Content,
	)

	switch {
	case validation.Is(e):
		return server.CreateSnippet400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.CreateSnippet404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.CreateSnippet403JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.CreateSnippet500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateSnippet200JSONResponse{
		Volume: volume,
		Status: "created",
	}, nil
}

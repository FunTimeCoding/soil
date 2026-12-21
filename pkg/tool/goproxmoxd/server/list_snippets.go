package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListSnippets(
	x context.Context,
	r server.ListSnippetsRequestObject,
) (server.ListSnippetsResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListSnippets404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListSnippets400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListSnippets500JSONResponse(*s.answer(x, e)), nil
	}

	entries, e := s.service.ListSnippets(x, instance)

	switch {
	case not_found.Is(e):
		return server.ListSnippets404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.ListSnippets403JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.ListSnippets500JSONResponse(*s.answer(x, e)), nil
	}

	var result server.ListSnippets200JSONResponse

	for _, v := range entries {
		result = append(
			result,
			server.SnippetItem{Name: v.Name(), Size: new(v.Size())},
		)
	}

	return result, nil
}

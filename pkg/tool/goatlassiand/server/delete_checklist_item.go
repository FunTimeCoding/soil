package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteChecklistItem(
	x context.Context,
	r server.DeleteChecklistItemRequestObject,
) (server.DeleteChecklistItemResponseObject, error) {
	items, e := s.service.DeleteChecklistItem(x, r.Key, r.Index)

	if validation.Is(e) || ambiguous.Is(e) || not_selected.Is(e) {
		return server.DeleteChecklistItem400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.DeleteChecklistItem403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.DeleteChecklistItem404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteChecklistItem503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteChecklistItem500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteChecklistItem200JSONResponse(
		convertChecklist(items),
	), nil
}

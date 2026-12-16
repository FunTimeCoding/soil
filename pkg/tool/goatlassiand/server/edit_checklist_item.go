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

func (s *Server) EditChecklistItem(
	x context.Context,
	r server.EditChecklistItemRequestObject,
) (server.EditChecklistItemResponseObject, error) {
	items, e := s.service.EditChecklistItem(x, r.Key, r.Index, r.Body.Text)

	if validation.Is(e) || ambiguous.Is(e) || not_selected.Is(e) {
		return server.EditChecklistItem400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.EditChecklistItem403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.EditChecklistItem404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.EditChecklistItem503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.EditChecklistItem500JSONResponse(*s.answer(x, e)), nil
	}

	return server.EditChecklistItem200JSONResponse(convertChecklist(items)), nil
}

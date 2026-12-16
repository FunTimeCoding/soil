package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetChecklist(
	x context.Context,
	r server.GetChecklistRequestObject,
) (server.GetChecklistResponseObject, error) {
	items, e := s.service.ReadChecklist(x, r.Key)

	if forbidden.Is(e) {
		return server.GetChecklist403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetChecklist404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetChecklist503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetChecklist500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetChecklist200JSONResponse(convertChecklist(items)), nil
}

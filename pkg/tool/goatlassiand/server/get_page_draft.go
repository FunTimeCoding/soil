package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetPageDraft(
	x context.Context,
	r server.GetPageDraftRequestObject,
) (server.GetPageDraftResponseObject, error) {
	result, e := s.service.PageDraft(x, r.Identifier)

	if forbidden.Is(e) {
		return server.GetPageDraft403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetPageDraft404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetPageDraft503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetPageDraft500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetPageDraft200JSONResponse(
		*convert.ConfluencePageDetail(result),
	), nil
}

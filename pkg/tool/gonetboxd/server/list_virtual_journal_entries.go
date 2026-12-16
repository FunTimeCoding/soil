package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListVirtualJournalEntries(
	x context.Context,
	r server.ListVirtualJournalEntriesRequestObject,
) (server.ListVirtualJournalEntriesResponseObject, error) {
	var limit int32
	var offset int32

	if r.Params.Limit != nil {
		limit = *r.Params.Limit
	}

	if r.Params.Offset != nil {
		offset = *r.Params.Offset
	}

	result, e := s.service.VirtualJournalEntries(x, r.Name, limit, offset)

	if ambiguous.Is(e) {
		return server.ListVirtualJournalEntries400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.ListVirtualJournalEntries404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.ListVirtualJournalEntries503JSONResponse(
				*error_response.New(e),
			),
			nil
	}

	if e != nil {
		return server.ListVirtualJournalEntries500JSONResponse(*s.answer(x, e)),
			nil
	}

	return server.ListVirtualJournalEntries200JSONResponse(
			convert.JournalEntries(result),
		),
		nil
}

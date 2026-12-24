package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetEntries(
	x context.Context,
	r server.GetEntriesRequestObject,
) (server.GetEntriesResponseObject, error) {
	f := entry_filter.New()

	if r.Params.System != nil {
		f.System(*r.Params.System)
	}

	if r.Params.Service != nil {
		f.Service(*r.Params.Service)
	}

	if r.Params.Actor != nil {
		f.Actor(*r.Params.Actor)
	}

	if r.Params.Start != nil {
		f.Start(*r.Params.Start)
	}

	if r.Params.End != nil {
		f.End(*r.Params.End)
	}

	if r.Params.Limit != nil {
		f.Limit(*r.Params.Limit)
	}

	entries, e := s.service.Entries(x, f)

	if validation.Is(e) {
		return server.GetEntries400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetEntries500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetEntries200JSONResponse(entryResponses(entries)), nil
}

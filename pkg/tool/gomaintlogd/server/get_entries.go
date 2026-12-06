package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/filter"
)

func (s *Server) GetEntries(
	x context.Context,
	r server.GetEntriesRequestObject,
) (server.GetEntriesResponseObject, error) {
	f := filter.New()

	if r.Params.System != nil {
		f.System = *r.Params.System
	}

	if r.Params.Service != nil {
		f.Service = *r.Params.Service
	}

	if r.Params.Actor != nil {
		f.Actor = *r.Params.Actor
	}

	if r.Params.Since != nil {
		f.Window.WithStart(*r.Params.Since)
	}

	if r.Params.Until != nil {
		f.Window.WithEnd(*r.Params.Until)
	}

	if r.Params.Limit != nil {
		f.Limit = *r.Params.Limit
	}

	entries, e := s.service.Entries(f)

	if e != nil {
		return server.GetEntries500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetEntries200JSONResponse(toResponse(entries)), nil
}

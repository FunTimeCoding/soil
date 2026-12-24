package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/web/error_response"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Server) PostEntry(
	x context.Context,
	r server.PostEntryRequestObject,
) (server.PostEntryResponseObject, error) {
	e := entry.Stub()
	e.Action = r.Body.Action
	e.Actor = *guard.Actor(x, r.Body.Actor)

	if r.Body.System != nil {
		e.System = *r.Body.System
	}

	if r.Body.Service != nil {
		e.Service = *r.Body.Service
	}

	if r.Body.Description != nil {
		e.Description = *r.Body.Description
	}

	if r.Body.Timestamp != nil {
		e.Timestamp = *r.Body.Timestamp
	}

	f := s.service.Add(x, e)

	if validation.Is(f) {
		return server.PostEntry400JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.PostEntry500JSONResponse(*s.answer(x, f)), nil
	}

	return server.PostEntry200JSONResponse(entryResponses([]entry.Entry{*e})[0]), nil
}

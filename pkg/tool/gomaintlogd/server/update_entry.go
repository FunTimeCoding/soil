package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/change"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) UpdateEntry(
	x context.Context,
	r server.UpdateEntryRequestObject,
) (server.UpdateEntryResponseObject, error) {
	c := change.New()
	c.Action = &r.Body.Action
	c.System = r.Body.System
	c.Service = r.Body.Service
	c.Description = r.Body.Description
	c.Timestamp = r.Body.Timestamp
	result, e := s.service.Update(x, uint(r.Id), c)

	if validation.Is(e) {
		return server.UpdateEntry400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.UpdateEntry404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.UpdateEntry500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdateEntry200JSONResponse(
		entryResponses([]entry.Entry{*result})[0],
	), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) UpdateJournalEntry(
	x context.Context,
	r server.UpdateJournalEntryRequestObject,
) (server.UpdateJournalEntryResponseObject, error) {
	var kind string
	var comments string

	if r.Body.Kind != nil {
		kind = *r.Body.Kind
	}

	if r.Body.Comments != nil {
		comments = *r.Body.Comments
	}

	result, e := s.service.UpdateJournalEntry(x, r.Identifier, kind, comments)

	if validation.Is(e) {
		return server.UpdateJournalEntry400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.UpdateJournalEntry503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.UpdateJournalEntry500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdateJournalEntry200JSONResponse(
			*convert.JournalEntry(result),
		),
		nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AddVirtualJournalEntry(
	x context.Context,
	r server.AddVirtualJournalEntryRequestObject,
) (server.AddVirtualJournalEntryResponseObject, error) {
	var kind string

	if r.Body.Kind != nil {
		kind = *r.Body.Kind
	}

	result, e := s.service.AddVirtualJournalEntry(
		x,
		r.Name,
		kind,
		r.Body.Comments,
	)

	if not_found.Is(e) {
		return server.AddVirtualJournalEntry404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.AddVirtualJournalEntry400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.AddVirtualJournalEntry503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.AddVirtualJournalEntry500JSONResponse(
			*s.answer(x, e),
		), nil
	}

	return server.AddVirtualJournalEntry201JSONResponse(
			*convert.JournalEntry(result),
		),
		nil
}

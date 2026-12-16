package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteJournalEntry(
	x context.Context,
	r server.DeleteJournalEntryRequestObject,
) (server.DeleteJournalEntryResponseObject, error) {
	e := s.service.DeleteJournalEntry(x, r.Identifier)

	if validation.Is(e) {
		return server.DeleteJournalEntry400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.DeleteJournalEntry409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteJournalEntry503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteJournalEntry500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteJournalEntry204Response{}, nil
}

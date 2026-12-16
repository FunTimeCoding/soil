package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AddNote(
	x context.Context,
	r server.AddNoteRequestObject,
) (server.AddNoteResponseObject, error) {
	result, f := s.service.CreateNote(
		x,
		int(r.Body.LinkIdentifier),
		r.Body.Text,
	)

	if not_found.Is(f) {
		return server.AddNote404JSONResponse(*error_response.New(f)), nil
	}

	if validation.Is(f) {
		return server.AddNote400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.AddNote403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.AddNote503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.AddNote500JSONResponse(*s.answer(x, f)), nil
	}

	return server.AddNote200JSONResponse{
		Identifier: int32(result.Identifier),
		Text:       result.Text,
	}, nil
}

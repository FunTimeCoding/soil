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

func (s *Server) EditNote(
	x context.Context,
	r server.EditNoteRequestObject,
) (server.EditNoteResponseObject, error) {
	result, f := s.service.UpdateNote(x, int(r.Identifier), r.Body.Text)

	if not_found.Is(f) {
		return server.EditNote404JSONResponse(*error_response.New(f)), nil
	}

	if validation.Is(f) {
		return server.EditNote400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.EditNote403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.EditNote503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.EditNote500JSONResponse(*s.answer(x, f)), nil
	}

	return server.EditNote200JSONResponse{
		Identifier: int32(result.Identifier),
		Text:       result.Text,
	}, nil
}

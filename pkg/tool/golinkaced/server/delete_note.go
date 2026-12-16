package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteNote(
	x context.Context,
	r server.DeleteNoteRequestObject,
) (server.DeleteNoteResponseObject, error) {
	e := s.service.DeleteNote(x, int(r.Identifier))

	if not_found.Is(e) {
		return server.DeleteNote404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.DeleteNote403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteNote503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteNote500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteNote200Response{}, nil
}

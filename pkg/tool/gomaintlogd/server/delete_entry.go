package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteEntry(
	x context.Context,
	r server.DeleteEntryRequestObject,
) (server.DeleteEntryResponseObject, error) {
	e := s.service.Delete(x, uint(r.Id))

	if not_found.Is(e) {
		return server.DeleteEntry404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteEntry500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteEntry204Response{}, nil
}

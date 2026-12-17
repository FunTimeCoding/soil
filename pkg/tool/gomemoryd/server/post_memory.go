package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostMemory(
	x context.Context,
	r server.PostMemoryRequestObject,
) (server.PostMemoryResponseObject, error) {
	m, e := s.service.CreateMemory(x, saveOption(*r.Body))

	if e != nil {
		if validation.Is(e) {
			return server.PostMemory400JSONResponse(*error_response.New(e)), nil
		}

		return server.PostMemory500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostMemory200JSONResponse{Identifier: m.Identifier}, nil
}

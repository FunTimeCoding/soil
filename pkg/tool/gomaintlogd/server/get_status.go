package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/server"
)

func (s *Server) GetStatus(
	x context.Context,
	_ server.GetStatusRequestObject,
) (server.GetStatusResponseObject, error) {
	count, e := s.service.Count(x)

	if e != nil {
		return server.GetStatus500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetStatus200JSONResponse{TotalEntries: count}, nil
}

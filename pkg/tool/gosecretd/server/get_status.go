package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetStatus(
	x context.Context,
	_ server.GetStatusRequestObject,
) (server.GetStatusResponseObject, error) {
	result, e := s.service.Status(x)

	if unavailable.Is(e) {
		return server.GetStatus503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetStatus500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetStatus200JSONResponse{
		Initialized: result.Initialized,
		Sealed:      result.Sealed,
		Version:     result.Version,
	}, nil
}

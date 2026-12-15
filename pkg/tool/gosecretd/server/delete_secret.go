package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
)

func (s *Server) DeleteSecret(
	x context.Context,
	r server.DeleteSecretRequestObject,
) (server.DeleteSecretResponseObject, error) {
	e := s.service.Delete(x, r.Params.Path)

	if validation.Is(e) {
		return server.DeleteSecret400JSONResponse{Error: e.Error()}, nil
	}

	if not_found.Is(e) {
		return server.DeleteSecret404JSONResponse{Error: e.Error()}, nil
	}

	if conflict.Is(e) {
		return server.DeleteSecret409JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.DeleteSecret503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.DeleteSecret500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteSecret200JSONResponse{Path: r.Params.Path}, nil
}

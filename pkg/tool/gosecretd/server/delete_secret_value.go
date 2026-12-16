package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteSecretValue(
	x context.Context,
	r server.DeleteSecretValueRequestObject,
) (server.DeleteSecretValueResponseObject, error) {
	result, e := s.service.Remove(x, r.Params.Path, r.Params.Key)

	if validation.Is(e) {
		return server.DeleteSecretValue400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.DeleteSecretValue404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteSecretValue503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteSecretValue500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteSecretValue200JSONResponse{
		Path: r.Params.Path,
		Keys: result,
	}, nil
}

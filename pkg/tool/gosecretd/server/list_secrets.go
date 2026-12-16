package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListSecrets(
	x context.Context,
	r server.ListSecretsRequestObject,
) (server.ListSecretsResponseObject, error) {
	path := ""

	if r.Params.Path != nil {
		path = *r.Params.Path
	}

	result, e := s.service.List(x, path)

	if validation.Is(e) {
		return server.ListSecrets400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListSecrets503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListSecrets500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListSecrets200JSONResponse{Path: path, Entries: result}, nil
}

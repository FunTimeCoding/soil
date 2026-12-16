package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PutSecret(
	x context.Context,
	r server.PutSecretRequestObject,
) (server.PutSecretResponseObject, error) {
	var values map[string]string

	if r.Body != nil {
		values = r.Body.Values
	}

	result, e := s.service.Merge(x, r.Params.Path, values)

	if validation.Is(e) {
		return server.PutSecret400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.PutSecret503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PutSecret500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PutSecret200JSONResponse{
		Path: r.Params.Path,
		Keys: result,
	}, nil
}

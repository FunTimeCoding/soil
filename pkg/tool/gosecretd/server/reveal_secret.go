package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RevealSecret(
	x context.Context,
	r server.RevealSecretRequestObject,
) (server.RevealSecretResponseObject, error) {
	result, e := s.service.Reveal(x, r.Params.Path, r.Params.Key)

	if validation.Is(e) {
		return server.RevealSecret400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.RevealSecret404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.RevealSecret503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RevealSecret500JSONResponse(*s.answer(x, e)), nil
	}

	return server.RevealSecret200JSONResponse{
		Path:  r.Params.Path,
		Key:   r.Params.Key,
		Value: result,
	}, nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PutAuthorityCertificate(
	x context.Context,
	r server.PutAuthorityCertificateRequestObject,
) (server.PutAuthorityCertificateResponseObject, error) {
	result, e := s.service.PutAuthorityCertificate(x, r.Body.Certificate)

	if validation.Is(e) {
		return server.PutAuthorityCertificate400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.PutAuthorityCertificate503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.PutAuthorityCertificate500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PutAuthorityCertificate200JSONResponse{Key: result.Key}, nil
}

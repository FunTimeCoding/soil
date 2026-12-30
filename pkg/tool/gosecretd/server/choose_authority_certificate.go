package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ChooseAuthorityCertificate(
	x context.Context,
	r server.ChooseAuthorityCertificateRequestObject,
) (server.ChooseAuthorityCertificateResponseObject, error) {
	e := s.service.ChooseAuthorityCertificate(x, r.Body.Certificate)

	if validation.Is(e) {
		return server.ChooseAuthorityCertificate400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.ChooseAuthorityCertificate404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.ChooseAuthorityCertificate503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.ChooseAuthorityCertificate500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ChooseAuthorityCertificate204Response{}, nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostAuthorityRequestCertificate(
	x context.Context,
	r server.PostAuthorityRequestCertificateRequestObject,
) (server.PostAuthorityRequestCertificateResponseObject, error) {
	result, e := s.service.CompleteAuthority(x, r.Name, r.Body.Certificate)

	if validation.Is(e) {
		return server.PostAuthorityRequestCertificate400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.PostAuthorityRequestCertificate404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if conflict.Is(e) {
		return server.PostAuthorityRequestCertificate409JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.PostAuthorityRequestCertificate503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.PostAuthorityRequestCertificate500JSONResponse(
			*s.answer(x, e),
		), nil
	}

	return server.PostAuthorityRequestCertificate200JSONResponse(
		*convert.Authority(result),
	), nil
}

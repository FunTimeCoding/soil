package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetCertificate(
	x context.Context,
	r server.GetCertificateRequestObject,
) (server.GetCertificateResponseObject, error) {
	result, e := s.service.Certificate(x, r.Serial)

	if not_found.Is(e) {
		return server.GetCertificate404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetCertificate500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetCertificate200JSONResponse(
		*convert.Certificate(result),
	), nil
}

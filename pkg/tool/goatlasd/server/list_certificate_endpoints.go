package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
)

func (s *Server) ListCertificateEndpoints(
	x context.Context,
	_ server.ListCertificateEndpointsRequestObject,
) (server.ListCertificateEndpointsResponseObject, error) {
	v, e := s.service.CertificateEndpoints(x)

	if e != nil {
		return server.ListCertificateEndpoints500JSONResponse(
			*s.answer(x, e),
		), nil
	}

	return server.ListCertificateEndpoints200JSONResponse(
		convert.CertificateEndpointSlice(v),
	), nil
}

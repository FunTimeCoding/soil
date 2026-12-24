package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetCertificates(
	x context.Context,
	r server.GetCertificatesRequestObject,
) (server.GetCertificatesResponseObject, error) {
	f := certificate_filter.New()

	if r.Params.Authority != nil {
		f.Authority(*r.Params.Authority)
	}

	if r.Params.Kind != nil {
		f.Kind(string(*r.Params.Kind))
	}

	if r.Params.ExpiryCutoff != nil {
		f.ExpiryCutoff(*r.Params.ExpiryCutoff)
	}

	if r.Params.Revoked != nil {
		f.Revoked(*r.Params.Revoked)
	}

	if r.Params.Limit != nil {
		f.Limit(*r.Params.Limit)
	}

	result, e := s.service.Certificates(x, f)

	if validation.Is(e) {
		return server.GetCertificates400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetCertificates500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetCertificates200JSONResponse(
		convert.Certificates(result),
	), nil
}

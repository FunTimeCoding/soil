package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetCheck(
	x context.Context,
	r server.GetCheckRequestObject,
) (server.GetCheckResponseObject, error) {
	port := constant.DefaultPort

	if r.Params.Port != nil {
		port = *r.Params.Port
	}

	result, e := s.service.CheckCertificate(
		x,
		r.Params.Host,
		port,
		text(r.Params.ServerName),
		text(r.Params.Starttls),
	)

	if validation.Is(e) {
		return server.GetCheck400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetCheck500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetCheck200JSONResponse(*result), nil
}

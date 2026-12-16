package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/convert"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) SetHost(
	x context.Context,
	r server.SetHostRequestObject,
) (server.SetHostResponseObject, error) {
	e := s.service.SetHost(
		x,
		r.Identifier,
		convert.HostRequest(r.Body),
		apply(r.Params.Apply),
	)

	if validation.Is(e) {
		return server.SetHost400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.SetHost404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.SetHost503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.SetHost500JSONResponse(*s.answer(x, e)), nil
	}

	return server.SetHost204Response{}, nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListServices(
	x context.Context,
	r server.ListServicesRequestObject,
) (server.ListServicesResponseObject, error) {
	result, e := s.service.Services(
		x,
		text(r.Params.Device),
		text(r.Params.VirtualMachine),
	)

	if validation.Is(e) {
		return server.ListServices400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListServices503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListServices500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListServices200JSONResponse(convert.Services(result)), nil
}

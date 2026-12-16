package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreatePowerOutlet(
	x context.Context,
	r server.CreatePowerOutletRequestObject,
) (server.CreatePowerOutletResponseObject, error) {
	o, e := s.service.CreatePowerOutlet(x, r.Name, r.Body.Name)

	if not_found.Is(e) {
		return server.CreatePowerOutlet404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreatePowerOutlet400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreatePowerOutlet503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreatePowerOutlet500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreatePowerOutlet201JSONResponse(*convert.PowerOutlet(o)), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateAddressRange(
	x context.Context,
	r server.CreateAddressRangeRequestObject,
) (server.CreateAddressRangeResponseObject, error) {
	status := ""

	if r.Body.Status != nil {
		status = *r.Body.Status
	}

	description := ""

	if r.Body.Description != nil {
		description = *r.Body.Description
	}

	result, e := s.service.CreateInternetAddressRange(
		x,
		r.Body.Start,
		r.Body.End,
		status,
		description,
	)

	if validation.Is(e) {
		return server.CreateAddressRange400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateAddressRange503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateAddressRange500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateAddressRange201JSONResponse(
			*convert.AddressRange(result),
		),
		nil
}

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

func (s *Server) CreateVirtualAddress(
	x context.Context,
	r server.CreateVirtualAddressRequestObject,
) (server.CreateVirtualAddressResponseObject, error) {
	a, e := s.service.CreateVirtualAddress(
		x,
		r.Name,
		r.Body.Interface,
		r.Body.Address,
		text(r.Body.Status),
		text(r.Body.DomainName),
	)

	if not_found.Is(e) {
		return server.CreateVirtualAddress404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreateVirtualAddress400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.CreateVirtualAddress503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.CreateVirtualAddress500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateVirtualAddress201JSONResponse(*convert.Address(a)), nil
}

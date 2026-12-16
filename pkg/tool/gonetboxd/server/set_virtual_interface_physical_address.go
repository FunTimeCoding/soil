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

func (s *Server) SetVirtualInterfacePhysicalAddress(
	x context.Context,
	r server.SetVirtualInterfacePhysicalAddressRequestObject,
) (server.SetVirtualInterfacePhysicalAddressResponseObject, error) {
	updated, e := s.service.SetVirtualInterfacePhysicalAddress(
		x,
		r.Name,
		r.Interface,
		r.Body.Address,
	)

	if not_found.Is(e) {
		return server.SetVirtualInterfacePhysicalAddress404JSONResponse(
				*error_response.New(e),
			),
			nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.SetVirtualInterfacePhysicalAddress400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.SetVirtualInterfacePhysicalAddress503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.SetVirtualInterfacePhysicalAddress500JSONResponse(
				*s.answer(x, e),
			),
			nil
	}

	return server.SetVirtualInterfacePhysicalAddress200JSONResponse(
			*convert.VirtualInterfacePhysicalAddress(updated, r.Body.Address),
		),
		nil
}

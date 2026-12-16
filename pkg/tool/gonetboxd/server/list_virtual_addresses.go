package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListVirtualAddresses(
	x context.Context,
	r server.ListVirtualAddressesRequestObject,
) (server.ListVirtualAddressesResponseObject, error) {
	addresses, e := s.service.VirtualMachineAddresses(x, r.Name)

	if ambiguous.Is(e) {
		return server.ListVirtualAddresses400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.ListVirtualAddresses404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.ListVirtualAddresses503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.ListVirtualAddresses500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListVirtualAddresses200JSONResponse(
			convert.Addresses(addresses),
		),
		nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListPrefixAddresses(
	x context.Context,
	r server.ListPrefixAddressesRequestObject,
) (server.ListPrefixAddressesResponseObject, error) {
	addresses, e := s.service.PrefixAddresses(x, r.Params.Prefix)

	if validation.Is(e) {
		return server.ListPrefixAddresses400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListPrefixAddresses503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListPrefixAddresses500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListPrefixAddresses200JSONResponse(
		convert.Addresses(addresses),
	), nil
}

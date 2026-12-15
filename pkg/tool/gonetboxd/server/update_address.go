package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/address_change"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func (s *Server) UpdateAddress(
	x context.Context,
	r server.UpdateAddressRequestObject,
) (server.UpdateAddressResponseObject, error) {
	d := address_change.New()
	d.DomainName = r.Body.DomainName
	d.Status = r.Body.Status
	d.Description = r.Body.Description
	result, e := s.service.UpdateAddress(x, r.Identifier, d)

	if not_found.Is(e) {
		return server.UpdateAddress404JSONResponse(*clientError(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.UpdateAddress400JSONResponse(*clientError(e)), nil
	}

	if unavailable.Is(e) {
		return server.UpdateAddress503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.UpdateAddress500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdateAddress200JSONResponse(*convert.Address(result)), nil
}

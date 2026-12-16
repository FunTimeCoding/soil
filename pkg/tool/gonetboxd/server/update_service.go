package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/service_change"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) UpdateService(
	x context.Context,
	r server.UpdateServiceRequestObject,
) (server.UpdateServiceResponseObject, error) {
	c := service_change.New()
	c.Name = r.Body.Name
	c.Protocol = r.Body.Protocol
	c.Ports = r.Body.Ports
	c.Addresses = r.Body.Addresses
	c.Description = r.Body.Description
	c.DomainNameOverride = r.Body.DomainNameOverride
	result, e := s.service.UpdateService(x, r.Identifier, c)

	if not_found.Is(e) {
		return server.UpdateService404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.UpdateService400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.UpdateService503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.UpdateService500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdateService200JSONResponse(*convert.Service(result)), nil
}

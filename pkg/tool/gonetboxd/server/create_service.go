package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/service_creation"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateService(
	x context.Context,
	r server.CreateServiceRequestObject,
) (server.CreateServiceResponseObject, error) {
	c := service_creation.New()
	c.Device = text(r.Body.Device)
	c.VirtualMachine = text(r.Body.VirtualMachine)
	c.Name = r.Body.Name
	c.Protocol = r.Body.Protocol
	c.Ports = r.Body.Ports
	c.Description = text(r.Body.Description)
	c.DomainNameOverride = text(r.Body.DomainNameOverride)

	if r.Body.Addresses != nil {
		c.Addresses = *r.Body.Addresses
	}

	result, e := s.service.CreateService(x, c)

	if not_found.Is(e) {
		return server.CreateService404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreateService400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateService503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateService500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateService201JSONResponse(*convert.Service(result)), nil
}

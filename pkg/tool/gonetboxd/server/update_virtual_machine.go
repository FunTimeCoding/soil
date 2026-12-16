package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/machine_change"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) UpdateVirtualMachine(
	x context.Context,
	r server.UpdateVirtualMachineRequestObject,
) (server.UpdateVirtualMachineResponseObject, error) {
	c := machine_change.New()
	c.Name = r.Body.Name
	c.PrimaryAddress = r.Body.PrimaryAddress
	c.Platform = r.Body.Platform
	c.Role = r.Body.Role
	c.Tenant = r.Body.Tenant
	c.Status = r.Body.Status
	c.LocalContext = r.Body.LocalContext

	if r.Body.CustomFields != nil {
		c.CustomFields = *r.Body.CustomFields
	}

	if r.Body.Cores != nil {
		c.Cores = new(float64(*r.Body.Cores))
	}

	if r.Body.Memory != nil {
		c.Memory = new(int32(*r.Body.Memory))
	}

	m, e := s.service.UpdateVirtualMachine(x, r.Name, c)

	if not_found.Is(e) {
		return server.UpdateVirtualMachine404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.UpdateVirtualMachine400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.UpdateVirtualMachine503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.UpdateVirtualMachine500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdateVirtualMachine200JSONResponse(
			*convert.VirtualMachine(m),
		),
		nil
}

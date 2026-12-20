package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/device_change"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) UpdateDevice(
	x context.Context,
	r server.UpdateDeviceRequestObject,
) (server.UpdateDeviceResponseObject, error) {
	c := device_change.New()
	c.Name = r.Body.Name
	c.PrimaryAddress = r.Body.PrimaryAddress
	c.ManagementAddress = r.Body.ManagementAddress
	c.Location = r.Body.Location
	c.Platform = r.Body.Platform
	c.Type = r.Body.Type
	c.Role = r.Body.Role
	c.Site = r.Body.Site
	c.Tenant = r.Body.Tenant
	c.Status = r.Body.Status
	c.Serial = r.Body.Serial
	c.Description = r.Body.Description
	c.LocalContext = r.Body.LocalContext

	if r.Body.CustomFields != nil {
		c.CustomFields = *r.Body.CustomFields
	}

	d, e := s.service.UpdateDevice(x, r.Name, c)

	if not_found.Is(e) {
		return server.UpdateDevice404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.UpdateDevice400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.UpdateDevice503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.UpdateDevice500JSONResponse(*s.answer(x, e)), nil
	}

	return server.UpdateDevice200JSONResponse(*convert.Device(d)), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetAnsibleInventory(
	x context.Context,
	r server.GetAnsibleInventoryRequestObject,
) (server.GetAnsibleInventoryResponseObject, error) {
	field := constant.AnsibleField

	if r.Params.Field != nil {
		field = *r.Params.Field
	}

	var site string

	if r.Params.Site != nil {
		site = *r.Params.Site
	}

	var tenant string

	if r.Params.Tenant != nil {
		tenant = *r.Params.Tenant
	}

	result, e := s.service.AnsibleInventory(x, field, site, tenant)

	if unavailable.Is(e) {
		return server.GetAnsibleInventory503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetAnsibleInventory500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetAnsibleInventory200TextResponse(result.Markup()), nil
}

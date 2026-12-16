package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreatePrefix(
	x context.Context,
	r server.CreatePrefixRequestObject,
) (server.CreatePrefixResponseObject, error) {
	site := ""

	if r.Body.Site != nil {
		site = *r.Body.Site
	}

	description := ""

	if r.Body.Description != nil {
		description = *r.Body.Description
	}

	p, e := s.service.CreatePrefix(x, r.Body.Prefix, site, description)

	if validation.Is(e) {
		return server.CreatePrefix400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreatePrefix503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreatePrefix500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreatePrefix201JSONResponse(*convert.Prefix(p)), nil
}

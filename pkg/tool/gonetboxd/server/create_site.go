package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateSite(
	x context.Context,
	r server.CreateSiteRequestObject,
) (server.CreateSiteResponseObject, error) {
	i, e := s.service.CreateSite(x, r.Body.Name)

	if validation.Is(e) {
		return server.CreateSite400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateSite503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateSite500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateSite201JSONResponse{
		Identifier: i.Identifier,
		Name:       i.Name,
	}, nil
}

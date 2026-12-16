package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateView(
	x context.Context,
	r server.CreateViewRequestObject,
) (server.CreateViewResponseObject, error) {
	var syntax string

	if r.Body.Syntax != nil {
		syntax = *r.Body.Syntax
	}

	v, e := s.service.CreateView(x, r.Body.Title, r.Body.Content, syntax)

	if unavailable.Is(e) {
		return server.CreateView503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateView500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateView200JSONResponse(*convertView(v)), nil
}

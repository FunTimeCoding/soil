package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) SaveView(
	x context.Context,
	r server.SaveViewRequestObject,
) (server.SaveViewResponseObject, error) {
	var path string

	if r.Body.FilePath != nil {
		path = *r.Body.FilePath
	}

	e := s.service.SaveView(x, r.Id, path)

	if validation.Is(e) {
		return server.SaveView400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.SaveView404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.SaveView503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.SaveView500JSONResponse(*s.answer(x, e)), nil
	}

	return server.SaveView204Response{}, nil
}

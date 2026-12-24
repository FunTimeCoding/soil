package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PutSystem(
	x context.Context,
	r server.PutSystemRequestObject,
) (server.PutSystemResponseObject, error) {
	v, packages := convert.Snapshot(r.Name, r.Body)
	e := s.system.Put(x, v, packages)

	if validation.Is(e) {
		return server.PutSystem400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PutSystem500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PutSystem204Response{}, nil
}

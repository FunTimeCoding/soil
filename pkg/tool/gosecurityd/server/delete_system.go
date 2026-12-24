package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteSystem(
	x context.Context,
	r server.DeleteSystemRequestObject,
) (server.DeleteSystemResponseObject, error) {
	e := s.system.Delete(x, r.Name)

	if not_found.Is(e) {
		return server.DeleteSystem404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteSystem500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteSystem204Response{}, nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostGroup(
	x context.Context,
	r server.PostGroupRequestObject,
) (server.PostGroupResponseObject, error) {
	result, e := s.service.CreateGroup(x, r.Body.Name)

	if validation.Is(e) {
		return server.PostGroup400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.PostGroup403JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.PostGroup409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.PostGroup503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostGroup500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostGroup200JSONResponse(*convert.Group(result)), nil
}

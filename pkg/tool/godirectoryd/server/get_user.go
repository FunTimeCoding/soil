package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetUser(
	x context.Context,
	_ server.GetUserRequestObject,
) (server.GetUserResponseObject, error) {
	result, e := s.service.Users(x)

	if forbidden.Is(e) {
		return server.GetUser403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetUser503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetUser500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetUser200JSONResponse(convert.Users(result)), nil
}

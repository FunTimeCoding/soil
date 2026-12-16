package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetGroup(
	x context.Context,
	_ server.GetGroupRequestObject,
) (server.GetGroupResponseObject, error) {
	result, e := s.service.Groups(x)

	if forbidden.Is(e) {
		return server.GetGroup403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetGroup503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetGroup500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetGroup200JSONResponse(convert.Groups(result)), nil
}

package server

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteGroupName(
	x context.Context,
	r server.DeleteGroupNameRequestObject,
) (server.DeleteGroupNameResponseObject, error) {
	e := s.service.DeleteGroup(x, r.Name)

	if not_found.Is(e) {
		return server.DeleteGroupName404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.DeleteGroupName403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteGroupName503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteGroupName500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteGroupName200JSONResponse{
		Message: fmt.Sprintf("deleted group: %s", r.Name),
	}, nil
}

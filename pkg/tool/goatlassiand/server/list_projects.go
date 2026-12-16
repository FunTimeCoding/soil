package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListProjects(
	x context.Context,
	_ server.ListProjectsRequestObject,
) (server.ListProjectsResponseObject, error) {
	result, e := s.service.Projects(x)

	if forbidden.Is(e) {
		return server.ListProjects403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListProjects503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListProjects500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListProjects200JSONResponse(convert.JiraProjects(result)), nil
}

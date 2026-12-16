package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetProject(
	x context.Context,
	r server.GetProjectRequestObject,
) (server.GetProjectResponseObject, error) {
	result, e := s.service.Project(x, r.Key)

	if forbidden.Is(e) {
		return server.GetProject403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetProject404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetProject503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetProject500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetProject200JSONResponse(*convert.JiraProject(result)), nil
}

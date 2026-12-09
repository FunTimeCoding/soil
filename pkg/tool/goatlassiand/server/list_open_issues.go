package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
)

func (s *Server) ListOpenIssues(
	x context.Context,
	r server.ListOpenIssuesRequestObject,
) (server.ListOpenIssuesResponseObject, error) {
	project := ""

	if r.Params.Project != nil {
		project = *r.Params.Project
	}

	result, e := s.service.OpenIssues(x, project)

	if validation.Is(e) {
		return server.ListOpenIssues400JSONResponse{Error: e.Error()}, nil
	}

	if forbidden.Is(e) {
		return server.ListOpenIssues403JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.ListOpenIssues503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.ListOpenIssues500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListOpenIssues200JSONResponse(convert.JiraIssues(result)), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) SearchIssues(
	x context.Context,
	r server.SearchIssuesRequestObject,
) (server.SearchIssuesResponseObject, error) {
	result, e := s.service.SearchIssues(x, r.Params.Query, r.Params.Limit)

	if validation.Is(e) {
		return server.SearchIssues400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.SearchIssues403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.SearchIssues503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.SearchIssues500JSONResponse(*s.answer(x, e)), nil
	}

	return server.SearchIssues200JSONResponse(convert.JiraIssues(result)), nil
}

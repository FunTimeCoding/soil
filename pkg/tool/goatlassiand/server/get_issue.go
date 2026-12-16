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

func (s *Server) GetIssue(
	x context.Context,
	r server.GetIssueRequestObject,
) (server.GetIssueResponseObject, error) {
	result, e := s.service.Issue(x, r.Key)

	if forbidden.Is(e) {
		return server.GetIssue403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetIssue404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetIssue503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetIssue500JSONResponse(*s.answer(x, e)), nil
	}

	converted := convert.JiraIssue(result)

	if r.Params.Comments != nil && *r.Params.Comments {
		converted.Comments = convert.JiraComments(result)
	}

	return server.GetIssue200JSONResponse(*converted), nil
}

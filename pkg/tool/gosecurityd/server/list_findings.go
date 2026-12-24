package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListFindings(
	x context.Context,
	r server.ListFindingsRequestObject,
) (server.ListFindingsResponseObject, error) {
	result, e := s.system.Groups(x, convert.Minimum(r.Params.Score))

	if validation.Is(e) {
		return server.ListFindings400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListFindings500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListFindings200JSONResponse(convert.FindingGroups(result)), nil
}

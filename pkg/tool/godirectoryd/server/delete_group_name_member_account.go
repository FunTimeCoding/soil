package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteGroupNameMemberAccount(
	x context.Context,
	r server.DeleteGroupNameMemberAccountRequestObject,
) (server.DeleteGroupNameMemberAccountResponseObject, error) {
	result, e := s.service.RemoveMember(x, r.Name, r.Account)

	if not_found.Is(e) {
		return server.DeleteGroupNameMemberAccount404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if forbidden.Is(e) {
		return server.DeleteGroupNameMemberAccount403JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.DeleteGroupNameMemberAccount503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.DeleteGroupNameMemberAccount500JSONResponse(
			*s.answer(x, e),
		), nil
	}

	return server.DeleteGroupNameMemberAccount200JSONResponse(
		*convert.Group(result),
	), nil
}

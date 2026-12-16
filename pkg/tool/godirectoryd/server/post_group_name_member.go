package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostGroupNameMember(
	x context.Context,
	r server.PostGroupNameMemberRequestObject,
) (server.PostGroupNameMemberResponseObject, error) {
	result, e := s.service.AddMember(x, r.Name, r.Body.Account)

	if not_found.Is(e) {
		return server.PostGroupNameMember404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.PostGroupNameMember403JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.PostGroupNameMember409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.PostGroupNameMember503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostGroupNameMember500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostGroupNameMember200JSONResponse(*convert.Group(result)), nil
}

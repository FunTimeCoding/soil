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

func (s *Server) DeleteUserAccount(
	x context.Context,
	r server.DeleteUserAccountRequestObject,
) (server.DeleteUserAccountResponseObject, error) {
	e := s.service.DeleteUser(x, r.Account)

	if not_found.Is(e) {
		return server.DeleteUserAccount404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.DeleteUserAccount403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteUserAccount503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteUserAccount500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteUserAccount200JSONResponse{
		Message: fmt.Sprintf("deleted user: %s", r.Account),
	}, nil
}

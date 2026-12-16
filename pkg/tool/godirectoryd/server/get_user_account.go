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

func (s *Server) GetUserAccount(
	x context.Context,
	r server.GetUserAccountRequestObject,
) (server.GetUserAccountResponseObject, error) {
	result, e := s.service.User(x, r.Account)

	if not_found.Is(e) {
		return server.GetUserAccount404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.GetUserAccount403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetUserAccount503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetUserAccount500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetUserAccount200JSONResponse(*convert.User(result)), nil
}

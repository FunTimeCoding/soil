package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PatchUserAccount(
	x context.Context,
	r server.PatchUserAccountRequestObject,
) (server.PatchUserAccountResponseObject, error) {
	result, e := s.service.ModifyUser(
		x,
		r.Account,
		text(r.Body.Name),
		text(r.Body.Surname),
		text(r.Body.Mail),
	)

	if validation.Is(e) {
		return server.PatchUserAccount400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.PatchUserAccount404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.PatchUserAccount403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.PatchUserAccount503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PatchUserAccount500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PatchUserAccount200JSONResponse(*convert.User(result)), nil
}

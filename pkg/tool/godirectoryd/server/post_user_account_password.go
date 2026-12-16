package server

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostUserAccountPassword(
	x context.Context,
	r server.PostUserAccountPasswordRequestObject,
) (server.PostUserAccountPasswordResponseObject, error) {
	e := s.service.SetPassword(x, r.Account, r.Body.Password)

	if validation.Is(e) {
		return server.PostUserAccountPassword400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.PostUserAccountPassword404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if forbidden.Is(e) {
		return server.PostUserAccountPassword403JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.PostUserAccountPassword503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.PostUserAccountPassword500JSONResponse(
			*s.answer(x, e),
		), nil
	}

	return server.PostUserAccountPassword200JSONResponse{
		Message: fmt.Sprintf("password set: %s", r.Account),
	}, nil
}

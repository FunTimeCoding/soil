package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteClaim(
	x context.Context,
	r server.DeleteClaimRequestObject,
) (server.DeleteClaimResponseObject, error) {
	e := s.service.Release(x, r.Params.Item, r.Params.Owner)

	if validation.Is(e) {
		return server.DeleteClaim400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteClaim500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteClaim204Response{}, nil
}

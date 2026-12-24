package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/convert"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PutClaim(
	x context.Context,
	r server.PutClaimRequestObject,
) (server.PutClaimResponseObject, error) {
	c, e := s.service.ClaimItem(x, r.Body.Item, r.Body.Owner)

	if validation.Is(e) {
		return server.PutClaim400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PutClaim500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PutClaim200JSONResponse(convert.Claim(c)), nil
}

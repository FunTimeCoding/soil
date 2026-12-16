package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetEntryPassword(
	_ context.Context,
	r server.GetEntryPasswordRequestObject,
) (server.GetEntryPasswordResponseObject, error) {
	password, found := s.service.Reveal(r.Identifier)

	if !found {
		return server.GetEntryPassword404JSONResponse(
			*error_response.New(not_found.New("entry", r.Identifier)),
		), nil
	}

	return server.GetEntryPassword200JSONResponse{Password: password}, nil
}

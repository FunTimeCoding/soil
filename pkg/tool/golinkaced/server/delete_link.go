package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteLink(
	x context.Context,
	r server.DeleteLinkRequestObject,
) (server.DeleteLinkResponseObject, error) {
	e := s.service.DeleteLink(x, int(r.Identifier))

	if not_found.Is(e) {
		return server.DeleteLink404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.DeleteLink403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteLink503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteLink500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteLink200Response{}, nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostRevocation(
	x context.Context,
	r server.PostRevocationRequestObject,
) (server.PostRevocationResponseObject, error) {
	result, e := s.service.Revoke(x, r.Serial)

	if not_found.Is(e) {
		return server.PostRevocation404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostRevocation500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostRevocation200JSONResponse(
		*convert.Certificate(result),
	), nil
}

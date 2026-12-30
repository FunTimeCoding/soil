package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteAuthorityRequest(
	x context.Context,
	r server.DeleteAuthorityRequestRequestObject,
) (server.DeleteAuthorityRequestResponseObject, error) {
	e := s.service.DiscardAuthorityRequest(x, r.Name)

	if validation.Is(e) {
		return server.DeleteAuthorityRequest400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.DeleteAuthorityRequest404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.DeleteAuthorityRequest503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.DeleteAuthorityRequest500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteAuthorityRequest204Response{}, nil
}

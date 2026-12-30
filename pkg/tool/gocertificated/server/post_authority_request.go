package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostAuthorityRequest(
	x context.Context,
	r server.PostAuthorityRequestRequestObject,
) (server.PostAuthorityRequestResponseObject, error) {
	result, e := s.service.RequestAuthority(x, r.Body)

	if validation.Is(e) {
		return server.PostAuthorityRequest400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.PostAuthorityRequest404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if conflict.Is(e) {
		return server.PostAuthorityRequest409JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.PostAuthorityRequest503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.PostAuthorityRequest500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostAuthorityRequest200JSONResponse(
		*convert.AuthorityRequest(result),
	), nil
}

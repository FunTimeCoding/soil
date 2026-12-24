package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostAuthority(
	x context.Context,
	r server.PostAuthorityRequestObject,
) (server.PostAuthorityResponseObject, error) {
	result, e := s.service.CreateAuthority(x, r.Body)

	if validation.Is(e) {
		return server.PostAuthority400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.PostAuthority404JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.PostAuthority409JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostAuthority500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostAuthority200JSONResponse(*convert.Authority(result)), nil
}

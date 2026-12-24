package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetAuthority(
	x context.Context,
	r server.GetAuthorityRequestObject,
) (server.GetAuthorityResponseObject, error) {
	result, e := s.service.Authority(x, r.Name)

	if not_found.Is(e) {
		return server.GetAuthority404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetAuthority500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetAuthority200JSONResponse(*convert.Authority(result)), nil
}

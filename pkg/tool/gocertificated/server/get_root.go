package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetRoot(
	x context.Context,
	_ server.GetRootRequestObject,
) (server.GetRootResponseObject, error) {
	result, e := s.service.Authority(x, constant.RootAuthority)

	if not_found.Is(e) {
		return server.GetRoot404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetRoot500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetRoot200TextResponse(result.Certificate), nil
}

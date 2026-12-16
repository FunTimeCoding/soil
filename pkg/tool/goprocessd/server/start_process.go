package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) StartProcess(
	x context.Context,
	r server.StartProcessRequestObject,
) (server.StartProcessResponseObject, error) {
	if e := s.service.Start(r.Name); e != nil {
		return server.StartProcess404JSONResponse(*error_response.New(e)), nil
	}

	return server.StartProcess204Response{}, nil
}

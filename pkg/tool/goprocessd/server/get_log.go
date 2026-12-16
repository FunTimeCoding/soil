package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetLog(
	x context.Context,
	r server.GetLogRequestObject,
) (server.GetLogResponseObject, error) {
	all := r.Params.All != nil && *r.Params.All
	lines, older, e := s.service.Log(r.Name, all)

	if e != nil {
		return server.GetLog404JSONResponse(*error_response.New(e)), nil
	}

	if lines == nil {
		lines = []string{}
	}

	return server.GetLog200JSONResponse{Lines: lines, Older: older}, nil
}

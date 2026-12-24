package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
)

func (s *Server) ListHosts(
	x context.Context,
	_ server.ListHostsRequestObject,
) (server.ListHostsResponseObject, error) {
	v, e := s.service.Hosts(x)

	if e != nil {
		return server.ListHosts500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListHosts200JSONResponse(convert.HostSlice(v)), nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListClusterTypes(
	x context.Context,
	_ server.ListClusterTypesRequestObject,
) (server.ListClusterTypesResponseObject, error) {
	types, e := s.service.ClusterTypes(x)

	if unavailable.Is(e) {
		return server.ListClusterTypes503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListClusterTypes500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListClusterTypes200JSONResponse(convert.ClusterTypes(types)), nil
}

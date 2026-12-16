package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListVirtualDisks(
	x context.Context,
	r server.ListVirtualDisksRequestObject,
) (server.ListVirtualDisksResponseObject, error) {
	disks, e := s.service.VirtualDisks(x, r.Name)

	if ambiguous.Is(e) {
		return server.ListVirtualDisks400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.ListVirtualDisks404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListVirtualDisks503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListVirtualDisks500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListVirtualDisks200JSONResponse(convert.Disks(disks)), nil
}

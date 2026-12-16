package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateVirtualDisk(
	x context.Context,
	r server.CreateVirtualDiskRequestObject,
) (server.CreateVirtualDiskResponseObject, error) {
	result, e := s.service.CreateVirtualDisk(
		x,
		r.Name,
		r.Body.Name,
		r.Body.Size,
	)

	if not_found.Is(e) {
		return server.CreateVirtualDisk404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreateVirtualDisk400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateVirtualDisk503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateVirtualDisk500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateVirtualDisk201JSONResponse(*convert.Disk(result)), nil
}

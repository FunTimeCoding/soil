package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListDeviceTags(
	x context.Context,
	r server.ListDeviceTagsRequestObject,
) (server.ListDeviceTagsResponseObject, error) {
	tags, e := s.service.DeviceTagNames(x, r.Name)

	if ambiguous.Is(e) {
		return server.ListDeviceTags400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.ListDeviceTags404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListDeviceTags503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListDeviceTags500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListDeviceTags200JSONResponse(tags), nil
}

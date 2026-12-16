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

func (s *Server) ListVirtualLabels(
	x context.Context,
	r server.ListVirtualLabelsRequestObject,
) (server.ListVirtualLabelsResponseObject, error) {
	labels, e := s.service.VirtualLabels(x, r.Name)

	if ambiguous.Is(e) {
		return server.ListVirtualLabels400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.ListVirtualLabels404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListVirtualLabels503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListVirtualLabels500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListVirtualLabels200JSONResponse(convert.Labels(labels)), nil
}

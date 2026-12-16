package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListSpaces(
	x context.Context,
	_ server.ListSpacesRequestObject,
) (server.ListSpacesResponseObject, error) {
	result, e := s.service.Spaces(x)

	if forbidden.Is(e) {
		return server.ListSpaces403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListSpaces503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListSpaces500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListSpaces200JSONResponse(convert.ConfluenceSpaces(result)), nil
}

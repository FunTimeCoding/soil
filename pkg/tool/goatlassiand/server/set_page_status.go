package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) SetPageStatus(
	x context.Context,
	r server.SetPageStatusRequestObject,
) (server.SetPageStatusResponseObject, error) {
	if r.Body.Status != "current" && r.Body.Status != "draft" {
		return server.SetPageStatus400JSONResponse(
			*error_response.New(
				validation.New(
					"status must be 'current' (publish) or 'draft' (unpublish)",
				),
			),
		), nil
	}

	result, e := s.service.SetPageStatus(x, r.Identifier, r.Body.Status)

	if forbidden.Is(e) {
		return server.SetPageStatus403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.SetPageStatus404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.SetPageStatus503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.SetPageStatus500JSONResponse(*s.answer(x, e)), nil
	}

	return server.SetPageStatus200JSONResponse(
		*convert.ConfluencePageDetail(result),
	), nil
}

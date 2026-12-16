package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetLinkTypes(
	x context.Context,
	_ server.GetLinkTypesRequestObject,
) (server.GetLinkTypesResponseObject, error) {
	types, e := s.service.LinkTypes(x)

	if forbidden.Is(e) {
		return server.GetLinkTypes403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetLinkTypes503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetLinkTypes500JSONResponse(*s.answer(x, e)), nil
	}

	var result server.GetLinkTypes200JSONResponse

	for _, t := range types {
		result = append(
			result,
			server.LinkType{
				Name:    t.Name,
				Inward:  t.Inward,
				Outward: t.Outward,
			},
		)
	}

	return result, nil
}

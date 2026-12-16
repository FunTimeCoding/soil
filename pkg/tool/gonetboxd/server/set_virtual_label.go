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

func (s *Server) SetVirtualLabel(
	x context.Context,
	r server.SetVirtualLabelRequestObject,
) (server.SetVirtualLabelResponseObject, error) {
	result, e := s.service.SetVirtualLabel(x, r.Name, r.Key, r.Body.Value)

	if not_found.Is(e) {
		return server.SetVirtualLabel404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.SetVirtualLabel400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.SetVirtualLabel503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.SetVirtualLabel500JSONResponse(*s.answer(x, e)), nil
	}

	return server.SetVirtualLabel200JSONResponse(*convert.Label(result)), nil
}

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

func (s *Server) CreateCustomField(
	x context.Context,
	r server.CreateCustomFieldRequestObject,
) (server.CreateCustomFieldResponseObject, error) {
	var objects []string

	if r.Body.ObjectTypes != nil {
		objects = *r.Body.ObjectTypes
	}

	result, e := s.service.CreateCustomField(
		x,
		r.Body.Name,
		text(r.Body.Label),
		text(r.Body.Kind),
		objects,
		text(r.Body.ChoiceSet),
	)

	if not_found.Is(e) {
		return server.CreateCustomField404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreateCustomField400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateCustomField503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateCustomField500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateCustomField201JSONResponse(*convert.CustomField(result)),
		nil
}

package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/types/edit_link_option"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) EditLink(
	x context.Context,
	r server.EditLinkRequestObject,
) (server.EditLinkResponseObject, error) {
	o := edit_link_option.Option{}

	if r.Body.Name != nil {
		o.Name = *r.Body.Name
	}

	if r.Body.Link != nil {
		o.Link = *r.Body.Link
	}

	if r.Body.Description != nil {
		o.Description = *r.Body.Description
	}

	if r.Body.Tags != nil {
		o.Tags = *r.Body.Tags
	}

	if r.Body.Lists != nil {
		o.Lists = *r.Body.Lists
	}

	result, e := s.service.EditLink(x, int(r.Identifier), o)

	if not_found.Is(e) {
		return server.EditLink404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) {
		return server.EditLink400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.EditLink403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.EditLink503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.EditLink500JSONResponse(*s.answer(x, e)), nil
	}

	return server.EditLink200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Title,
		Link:       result.Link,
	}, nil
}

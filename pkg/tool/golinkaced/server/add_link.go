package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AddLink(
	x context.Context,
	r server.AddLinkRequestObject,
) (server.AddLinkResponseObject, error) {
	value := ""

	if r.Body.List != nil {
		value = *r.Body.List
	}

	listIdentifier, e := s.service.ResolveList(x, value)

	if validation.Is(e) {
		return server.AddLink400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.AddLink403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.AddLink503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.AddLink500JSONResponse(*s.answer(x, e)), nil
	}

	name := ""

	if r.Body.Name != nil {
		name = *r.Body.Name
	}

	if name == "" {
		name = r.Body.Link
	}

	result, f := s.service.CreateLink(x, r.Body.Link, name, listIdentifier, nil)

	if validation.Is(f) {
		return server.AddLink400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.AddLink403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.AddLink503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.AddLink500JSONResponse(*s.answer(x, f)), nil
	}

	return server.AddLink200JSONResponse{
		Identifier: int32(result.Identifier),
		Name:       result.Title,
		Link:       result.Link,
	}, nil
}

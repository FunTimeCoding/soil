package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) EditPage(
	x context.Context,
	r server.EditPageRequestObject,
) (server.EditPageResponseObject, error) {
	title := ""
	message := ""
	draft := false

	if r.Body.Title != nil {
		title = *r.Body.Title
	}

	if r.Body.Message != nil {
		message = *r.Body.Message
	}

	if r.Body.Draft != nil {
		draft = *r.Body.Draft
	}

	result, e := s.service.EditPage(
		x,
		r.Identifier,
		r.Body.OldText,
		r.Body.NewText,
		title,
		message,
		draft,
	)

	if validation.Is(e) || ambiguous.Is(e) {
		return server.EditPage400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.EditPage403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.EditPage404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.EditPage503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.EditPage500JSONResponse(*s.answer(x, e)), nil
	}

	return server.EditPage200JSONResponse(
		*convert.ConfluencePageDetail(result),
	), nil
}

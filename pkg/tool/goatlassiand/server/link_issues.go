package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) LinkIssues(
	x context.Context,
	r server.LinkIssuesRequestObject,
) (server.LinkIssuesResponseObject, error) {
	linkType := "Relates"

	if r.Body.LinkType != nil {
		linkType = *r.Body.LinkType
	}

	e := s.service.LinkIssues(x, r.Key, r.Body.TargetKey, linkType)

	if validation.Is(e) {
		return server.LinkIssues400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.LinkIssues403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.LinkIssues404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.LinkIssues503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.LinkIssues500JSONResponse(*s.answer(x, e)), nil
	}

	return server.LinkIssues204Response{}, nil
}
